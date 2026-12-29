package f4review

import (
	"crypto/sha256"
	"fmt"
	"github.com/SemperSupra/stellar-chronodynamics/f3review"
	"testing"
)

var raw = []byte(`[{"id":"disrupted","evidence_class":"SYNTHETIC","days":[{"day":10,"society":{"events":[{"kind":"TEST","before":1,"after":2}]}}]}]`)

func fixture() f3review.Input {
	return f3review.Input{ReviewMode: f3review.SyntheticMode, Candidates: []f3review.Candidate{{ID: "10-0", Day: 10, Kind: "TEST", Text: "Fictional record: TEST (before 1, after 2).", Witnesses: []f3review.WitnessRef{{Source: fmt.Sprintf("histories.json:sha256:%x:disrupted", sha256.Sum256(raw)), Day: 10, Index: 0}}, EvidenceClass: "SYNTHETIC"}}, Preferences: f3review.Preferences{Origin: "scripted test"}}
}
func TestNeutralAndCanonical(t *testing.T) {
	in := fixture()
	r, e := Run(raw, in)
	if e != nil || len(r.Review.Pending) != 1 || len(r.Canonical) != 0 {
		t.Fatal(r, e)
	}
	in.Decisions = []f3review.Decision{{Sequence: 1, CandidateID: "10-0", Action: "ACCEPT", ExpectedText: in.Candidates[0].Text, Actor: "scripted", Reason: "test"}}
	r, e = Run(raw, in)
	if e != nil || len(r.Canonical) != 1 || len(r.Unverified) != 0 {
		t.Fatal(r, e)
	}
}
func TestEditedNeverVerified(t *testing.T) {
	in := fixture()
	in.Decisions = []f3review.Decision{{Sequence: 1, CandidateID: "10-0", Action: "EDIT", ExpectedText: in.Candidates[0].Text, EditedText: "unsupported invented cause", Actor: "scripted", Reason: "test"}, {Sequence: 2, CandidateID: "10-0", Action: "ACCEPT", ExpectedRevision: 1, ExpectedText: "unsupported invented cause", Actor: "scripted", Reason: "test"}}
	r, e := Run(raw, in)
	if e != nil || len(r.Unverified) != 1 || len(r.Canonical) != 0 {
		t.Fatal(r, e)
	}
}
func TestWitnessRefusals(t *testing.T) {
	for _, change := range []func(*f3review.Input){func(i *f3review.Input) { i.Candidates[0].Witnesses[0].Index = 1 }, func(i *f3review.Input) { i.Candidates[0].Witnesses[0].Source = "other" }, func(i *f3review.Input) { i.Candidates[0].Text = "false" }, func(i *f3review.Input) { i.Candidates[0].Day = 11 }, func(i *f3review.Input) { i.Candidates = nil }, func(i *f3review.Input) { i.Candidates[0].Kind = "wrong" }} {
		in := fixture()
		change(&in)
		if _, e := Run(raw, in); e == nil {
			t.Fatal("accepted mismatch")
		}
	}
}
