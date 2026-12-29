// Package correction compares two immutable synthetic runs without persisting decisions.
package correction

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/SemperSupra/stellar-chronodynamics/e5society"
	"github.com/SemperSupra/stellar-chronodynamics/f4review"
	"github.com/SemperSupra/stellar-chronodynamics/integrated"
	"github.com/SemperSupra/stellar-chronodynamics/internal/dossierhistory"
)

const Parameter = "disrupted.initial_damage_shock"

type Request struct {
	BaseSHA256 string `json:"base_sha256"`
	ScenarioID string `json:"scenario_id"`
	HistoryID  string `json:"history_id"`
	Parameter  string `json:"parameter"`
	Old        int64  `json:"old"`
	New        int64  `json:"new"`
	Reason     string `json:"reason"`
}

type Change struct {
	BeforeID string          `json:"before_id,omitempty"`
	AfterID  string          `json:"after_id,omitempty"`
	Before   *f4review.Event `json:"before,omitempty"`
	After    *f4review.Event `json:"after,omitempty"`
}

type Result struct {
	BaseSHA256      string          `json:"base_sha256"`
	CandidateSHA256 string          `json:"candidate_sha256"`
	Candidate       json.RawMessage `json:"candidate"`
	Changes         []Change        `json:"changes"`
	AffectedDays    []int           `json:"affected_days"`
	Limitation      string          `json:"limitation"`
}

func id(hash string, day, i int) string {
	return fmt.Sprintf("histories.json:sha256:%s:disrupted:%d:%d", hash, day, i)
}

// Preview compares event positions, including any insertions or removals.
// The digest covers Candidate's original bytes before any JSON re-encoding.
func Preview(s integrated.Scenario, req Request) (Result, error) {
	if req.HistoryID != "disrupted" || req.Parameter != Parameter || req.ScenarioID != s.ID {
		return Result{}, errors.New("LOCKED_FIELD")
	}
	if req.Old != 60 || req.New < 0 || req.New > e5society.MaxDamage || req.New == req.Old ||
		strings.TrimSpace(req.Reason) == "" || len(req.Reason) > 1024 {
		return Result{}, errors.New("INVALID_INPUT")
	}
	base, err := dossierhistory.Generate(s, 60)
	if err != nil {
		return Result{}, err
	}
	if fmt.Sprintf("%x", sha256.Sum256(base)) != req.BaseSHA256 {
		return Result{}, errors.New("STALE_REVISION")
	}
	candidate, err := dossierhistory.Generate(s, req.New)
	if err != nil {
		return Result{}, err
	}
	out := Result{BaseSHA256: req.BaseSHA256, CandidateSHA256: fmt.Sprintf("%x", sha256.Sum256(candidate)),
		Candidate: candidate, Limitation: "Synthetic preview only. No causal inference, acceptance or persistence."}
	var a, b [2]struct {
		Days []json.RawMessage `json:"days"`
	}
	if json.Unmarshal(base, &a) != nil || json.Unmarshal(candidate, &b) != nil || len(a[1].Days) != len(b[1].Days) {
		return Result{}, errors.New("VALIDATION_FAILED")
	}
	for n, record := range a[1].Days {
		next := b[1].Days[n]
		if bytes.Equal(record, next) {
			continue
		}
		var x, y f4review.Day
		if json.Unmarshal(record, &x) != nil || json.Unmarshal(next, &y) != nil || x.Day != y.Day {
			return Result{}, errors.New("VALIDATION_FAILED")
		}
		out.AffectedDays = append(out.AffectedDays, x.Day)
		left, right := x.Society.Events, y.Society.Events
		for i := 0; i < len(left) || i < len(right); i++ {
			if i < len(left) && i < len(right) && left[i] == right[i] {
				continue
			}
			var change Change
			if i < len(left) {
				change.BeforeID, change.Before = id(req.BaseSHA256, x.Day, i), &left[i]
			}
			if i < len(right) {
				change.AfterID, change.After = id(out.CandidateSHA256, x.Day, i), &right[i]
			}
			out.Changes = append(out.Changes, change)
		}
	}
	return out, nil
}
