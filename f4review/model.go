// Package f4review binds caller review choices to exact synthetic model witnesses.
// It cannot authenticate an operator or establish semantic equivalence of free text.
package f4review

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"github.com/SemperSupra/stellar-chronodynamics/f3review"
)

type Event struct {
	Kind   string `json:"kind"`
	Before int64  `json:"before"`
	After  int64  `json:"after"`
}
type Day struct {
	Day     int `json:"day"`
	Society struct {
		Events []Event `json:"events"`
	} `json:"society"`
}
type History struct {
	ID            string `json:"id"`
	EvidenceClass string `json:"evidence_class"`
	Days          []Day  `json:"days"`
}
type Selection struct {
	ID        string                `json:"id"`
	Wording   string                `json:"wording"`
	Status    string                `json:"status"`
	Witnesses []f3review.WitnessRef `json:"witnesses"`
}
type Result struct {
	SourceSHA256 string          `json:"source_sha256"`
	Review       f3review.Result `json:"review"`
	Canonical    []Selection     `json:"canonical_accepted"`
	Unverified   []Selection     `json:"unverified_accepted"`
	Limitation   string          `json:"limitation"`
}

func Run(raw []byte, in f3review.Input) (Result, error) {
	if len(raw) == 0 || len(raw) > 4<<20 {
		return Result{}, fmt.Errorf("history size")
	}
	var hs []History
	if err := json.Unmarshal(raw, &hs); err != nil {
		return Result{}, err
	}
	hash := sha256.Sum256(raw)
	digest := hex.EncodeToString(hash[:])
	source := "histories.json:sha256:" + digest + ":disrupted"
	var h *History
	for i := range hs {
		if hs[i].ID == "disrupted" {
			if h != nil {
				return Result{}, fmt.Errorf("duplicate history")
			}
			h = &hs[i]
		}
	}
	if h == nil || h.EvidenceClass != "SYNTHETIC" {
		return Result{}, fmt.Errorf("open synthetic history unavailable")
	}
	expected := map[string]f3review.Candidate{}
	last := -1
	for _, d := range h.Days {
		if d.Day <= last || d.Day < 0 {
			return Result{}, fmt.Errorf("history chronology")
		}
		last = d.Day
		for i, e := range d.Society.Events {
			id := fmt.Sprintf("%d-%d", d.Day, i)
			expected[id] = f3review.Candidate{ID: id, Day: d.Day, Kind: e.Kind, Text: fmt.Sprintf("Fictional record: %s (before %d, after %d).", e.Kind, e.Before, e.After), Witnesses: []f3review.WitnessRef{{Source: source, Day: d.Day, Index: i}}, EvidenceClass: "SYNTHETIC"}
		}
	}
	if len(expected) != len(in.Candidates) || len(expected) == 0 {
		return Result{}, fmt.Errorf("candidate coverage mismatch")
	}
	seen := map[string]bool{}
	for _, c := range in.Candidates {
		x, ok := expected[c.ID]
		if !ok || seen[c.ID] || c.Day != x.Day || c.Kind != x.Kind || c.Text != x.Text || c.EvidenceClass != x.EvidenceClass || len(c.Witnesses) != 1 || c.Witnesses[0] != x.Witnesses[0] {
			return Result{}, fmt.Errorf("candidate witness mismatch: %s", c.ID)
		}
		seen[c.ID] = true
	}
	review, err := f3review.Run(in)
	if err != nil {
		return Result{}, err
	}
	r := Result{SourceSHA256: digest, Review: review, Canonical: []Selection{}, Unverified: []Selection{}, Limitation: "Witness match verifies literal synthetic event wording only. Arbitrary edited prose is never semantically validated or published by this tool. Operator identity/preferences are caller-supplied; no inferred approval, no evidence of real-world events."}
	for _, a := range review.Accepted {
		s := Selection{ID: a.Candidate.ID, Wording: a.Wording, Witnesses: a.Candidate.Witnesses, Status: "UNVERIFIED_EDITED_WORDING"}
		if a.Wording == expected[a.Candidate.ID].Text {
			s.Status = "CANONICAL_SYNTHETIC_WITNESS"
			r.Canonical = append(r.Canonical, s)
		} else {
			r.Unverified = append(r.Unverified, s)
		}
	}
	return r, nil
}
