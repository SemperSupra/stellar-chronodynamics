// Package workbench provides deterministic read-only inspection of synthetic histories.
package workbench

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/SemperSupra/stellar-chronodynamics/f3review"
	"github.com/SemperSupra/stellar-chronodynamics/f4review"
)

const MaxHistory = 4 << 20

type Failure struct {
	Code string `json:"code"`
}

type Envelope struct {
	SchemaVersion string   `json:"schema_version"`
	Operation     string   `json:"operation"`
	Status        string   `json:"status"`
	SourceSHA256  string   `json:"source_sha256"`
	EvidenceIDs   []string `json:"evidence_ids"`
	Result        any      `json:"result"`
	Limitations   []string `json:"limitations"`
	Error         *Failure `json:"error,omitempty"`
}

type Summary struct {
	ID            string `json:"id"`
	EvidenceClass string `json:"evidence_class"`
	Days          []int  `json:"days"`
}

type history struct {
	ID            string            `json:"id"`
	EvidenceClass string            `json:"evidence_class"`
	Limitations   []string          `json:"limitations"`
	Days          []json.RawMessage `json:"days"`
}

type day struct {
	Day     *int `json:"day"`
	Society struct {
		Events json.RawMessage `json:"events"`
	} `json:"society"`
}

type event struct {
	Day    *int   `json:"day"`
	Kind   string `json:"kind"`
	Before *int64 `json:"before"`
	After  *int64 `json:"after"`
}

// Inspect derives a digest from supplied bytes. Use InspectPinned to check an external digest.
func Inspect(raw []byte, id string) Envelope {
	return inspect(raw, "", id, false)
}

func InspectPinned(raw []byte, expectedSHA, id string) Envelope {
	return inspect(raw, expectedSHA, id, true)
}

func inspect(raw []byte, expected, id string, pinned bool) Envelope {
	out := Envelope{SchemaVersion: "v1", Operation: "inspect", Status: "OK", EvidenceIDs: []string{},
		Limitations: []string{"Synthetic scenarios only. No causal inference, scientific validation or approval."}}
	fail := func(code string) Envelope {
		return Envelope{SchemaVersion: "v1", Operation: "inspect", Status: "ERROR", SourceSHA256: out.SourceSHA256,
			EvidenceIDs: []string{}, Limitations: out.Limitations[:1], Error: &Failure{Code: code}}
	}
	if len(raw) > MaxHistory {
		return fail("LIMIT_EXCEEDED")
	}
	out.SourceSHA256 = fmt.Sprintf("%x", sha256.Sum256(raw))
	if pinned {
		if _, err := hex.DecodeString(expected); err != nil || len(expected) != 64 {
			return fail("INVALID_INPUT")
		}
		if expected != out.SourceSHA256 {
			return fail("STALE_REVISION")
		}
	}
	var histories []history
	if !utf8.Valid(raw) || json.Unmarshal(raw, &histories) != nil || len(histories) != 2 {
		return fail("INVALID_INPUT")
	}
	prefix := "histories.json:sha256:" + out.SourceSHA256 + ":"
	if strings.HasPrefix(id, "histories.json:sha256:") && !strings.HasPrefix(id, prefix) {
		return fail("STALE_REVISION")
	}
	in := f3review.Input{ReviewMode: f3review.CallerMode, Preferences: f3review.Preferences{Origin: "Neutral inspection only."}}
	seen := map[string]bool{}
	var list []Summary
	count := 0
	for _, h := range histories {
		if seen[h.ID] || (h.ID != "steady" && h.ID != "disrupted") || h.EvidenceClass != "SYNTHETIC" || len(h.Days) == 0 {
			return fail("VALIDATION_FAILED")
		}
		seen[h.ID] = true
		summary := Summary{ID: h.ID, EvidenceClass: h.EvidenceClass}
		source := prefix + h.ID
		last := -1
		for _, record := range h.Days {
			var d day
			var events []event
			if json.Unmarshal(record, &d) != nil || d.Day == nil || *d.Day <= last || *d.Day > f3review.MaxDay || json.Unmarshal(d.Society.Events, &events) != nil {
				return fail("VALIDATION_FAILED")
			}
			last = *d.Day
			summary.Days = append(summary.Days, last)
			key := fmt.Sprintf("%s:%d", h.ID, last)
			if id == key {
				out.Result = record
			}
			for i, e := range events {
				count++
				if count > f3review.MaxCandidates {
					return fail("LIMIT_EXCEEDED")
				}
				if e.Day == nil || *e.Day != last || e.Before == nil || e.After == nil || strings.TrimSpace(e.Kind) == "" {
					return fail("VALIDATION_FAILED")
				}
				token := fmt.Sprintf("%s:%d:%d", source, last, i)
				if id == token {
					out.Result = e
				}
				if id == "" || id == h.ID || id == key || id == token {
					out.EvidenceIDs = append(out.EvidenceIDs, token)
				}
				if h.ID == "disrupted" {
					in.Candidates = append(in.Candidates, f3review.Candidate{
						ID: fmt.Sprintf("%d-%d", last, i), Day: last, Kind: e.Kind, EvidenceClass: h.EvidenceClass,
						Text: fmt.Sprintf("Fictional record: %s (before %d, after %d).", e.Kind, *e.Before, *e.After),
						Witnesses: []f3review.WitnessRef{{Source: source, Day: last, Index: i}},
					})
				}
			}
		}
		if id == h.ID {
			out.Result = summary
		}
		list = append(list, summary)
		for _, limitation := range h.Limitations {
			out.Limitations = append(out.Limitations, h.ID+": "+limitation)
		}
	}
	neutral, err := f4review.Run(raw, in)
	if err != nil || len(neutral.Canonical)+len(neutral.Unverified) != 0 {
		return fail("VALIDATION_FAILED")
	}
	if id == "" {
		out.Result = list
	}
	if out.Result == nil {
		return fail("NOT_FOUND")
	}
	return out
}
