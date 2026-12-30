// Package journal is an offline, single-writer synthetic fixture harness.
package journal

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/SemperSupra/stellar-chronodynamics/integrated"
	"github.com/SemperSupra/stellar-chronodynamics/internal/workbench/correction"
)

const Mode = "SYNTHETIC_OPERATOR_FIXTURE"

type Request struct {
	ID              string             `json:"id"`
	ExpectedHead    string             `json:"expected_head"`
	Mode            string             `json:"mode"`
	Action          string             `json:"action"`
	Reason          string             `json:"reason"`
	CandidateSHA256 string             `json:"candidate_sha256"`
	Confirm         bool               `json:"confirm"`
	Proposal        correction.Request `json:"proposal"`
}

type Receipt struct {
	Head           string  `json:"head"`
	ActiveSHA256   string  `json:"active_sha256"`
	Request        Request `json:"request"`
	ProposalSHA256 string  `json:"proposal_sha256"`
	Validation     string  `json:"validation"`
}

func digest(data []byte) string { return fmt.Sprintf("%x", sha256.Sum256(data)) }

func verify(s integrated.Scenario, r Request, active string) (Receipt, []byte, error) {
	if r.Mode != Mode || !r.Confirm || strings.TrimSpace(r.ID) == "" || len(r.ID) > 128 ||
		strings.TrimSpace(r.Reason) == "" || len(r.Reason) > 1024 {
		return Receipt{}, nil, errors.New("invalid synthetic confirmation")
	}
	c, err := correction.Preview(s, r.Proposal)
	if err != nil || c.CandidateSHA256 != r.CandidateSHA256 || digest(c.Candidate) != r.CandidateSHA256 {
		return Receipt{}, nil, errors.New("preview verification failed")
	}
	if active == "" {
		active = c.BaseSHA256
	}
	switch r.Action {
	case "APPROVE":
		active = c.CandidateSHA256
	case "REJECT":
	case "RESTORE":
		active = c.BaseSHA256
	default:
		return Receipt{}, nil, errors.New("unknown action")
	}
	p, _ := json.Marshal(r.Proposal)
	rec := Receipt{"", active, r, digest(p), "SYNTHETIC_PREVIEW_RECOMPUTED"}
	data, err := json.Marshal(rec)
	rec.Head = digest(data)
	return rec, data, err
}

// Replay validates every ancestor, then recomputes all previews oldest first.
func Replay(dir string, s integrated.Scenario) ([]Receipt, error) {
	b, err := os.ReadFile(filepath.Join(dir, "HEAD"))
	if errors.Is(err, os.ErrNotExist) {
		entries, readErr := os.ReadDir(dir)
        if readErr != nil { return nil, readErr }
        for _, entry := range entries {
            if entry.Name() != ".writer" || !entry.IsDir() {
                return nil, errors.New("missing HEAD in nonempty journal; preserve directory for recovery")
            }
        }
        return []Receipt{}, nil
	}
	if err != nil {
		return nil, err
	}
	if len(b) != 64 {
		return nil, errors.New("invalid head")
	}
	var records []Receipt
	seen := map[string]bool{}
	for key := string(b); key != ""; {
		if _, err := hex.DecodeString(key); err != nil || len(key) != 64 || len(records) >= 256 {
			return nil, errors.New("invalid or oversized chain")
		}
		data, err := os.ReadFile(filepath.Join(dir, key))
		var rec Receipt
		if err != nil || digest(data) != key || json.Unmarshal(data, &rec) != nil || seen[rec.Request.ID] {
			return nil, errors.New("invalid journal object")
		}
		seen[rec.Request.ID] = true
		rec.Head = key
		records = append(records, rec)
		key = rec.Request.ExpectedHead
	}
	result := []Receipt{}
	active := ""
	for i := len(records)-1; i >= 0; i-- {
		rec, _, err := verify(s, records[i].Request, active)
		if err != nil || rec != records[i] {
			return nil, errors.New("replay mismatch")
		}
		result = append(result, rec)
		active = rec.ActiveSHA256
	}
	return result, nil
}

func publish(dir, name string, data []byte) error {
	f, err := os.CreateTemp(dir, ".staged-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if err = os.Rename(f.Name(), filepath.Join(dir, name)); err != nil {
		return err
	}
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer d.Close()
	return d.Sync()
}

func Apply(dir string, s integrated.Scenario, r Request) (Receipt, error) {
	return apply(dir, s, r, publish)
}

func apply(dir string, s integrated.Scenario, r Request, write func(string,string,[]byte) error) (Receipt, error) {
	lock := filepath.Join(dir, ".writer")
	if err := os.Mkdir(lock, 0700); err != nil {
		return Receipt{}, err
	}
	defer os.Remove(lock)
	records, err := Replay(dir, s)
	if err != nil {
		return Receipt{}, err
	}
	head, active := "", ""
	for _, old := range records {
		if old.Request.ID == r.ID {
			if old.Request != r {
				return Receipt{}, errors.New("request ID reused")
			}
			return old, nil
		}
		head, active = old.Head, old.ActiveSHA256
	}
	if head != r.ExpectedHead || len(records) >= 256 {
		return Receipt{}, errors.New("stale or full journal")
	}
	rec, data, err := verify(s, r, active)
	if err != nil {
		return Receipt{}, err
	}
	old, err := os.ReadFile(filepath.Join(dir, rec.Head))
	if errors.Is(err, os.ErrNotExist) {
		if err = write(dir, rec.Head, data); err != nil {
			return Receipt{}, err
		}
	} else if err != nil || !bytes.Equal(old, data) {
		return Receipt{}, errors.New("object conflict")
	}
	if err := write(dir, "HEAD", []byte(rec.Head)); err != nil {
		return Receipt{}, err
	}
	return rec, nil
}
