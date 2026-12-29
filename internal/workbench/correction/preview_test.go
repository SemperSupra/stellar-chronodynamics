package correction

import (
	"bytes"
	"encoding/json"
	"os"
	"reflect"
	"testing"

	"github.com/SemperSupra/stellar-chronodynamics/integrated"
	"github.com/SemperSupra/stellar-chronodynamics/internal/dossierhistory"
)

func TestPreview(t *testing.T) {
	data, err := os.ReadFile("../../../fixtures/integrated-timely.json")
	var s integrated.Scenario
	if err != nil || json.Unmarshal(data, &s) != nil {
		t.Fatal("fixture unavailable", err)
	}
	req := Request{"85097aed97618bf5d2277720d614682649448a2e7ed42ddd05b1ba93acb87589", s.ID, "disrupted", Parameter, 60, 40, "Synthetic sensitivity check"}
	a, err := Preview(s, req)
	if err != nil || len(a.Changes) == 0 || len(a.AffectedDays) == 0 {
		t.Fatal("missing changes", err)
	}
	b, err := Preview(s, req)
	if err != nil || !reflect.DeepEqual(a, b) {
		t.Fatal("unstable preview")
	}
	c := a.Changes[0]
	if c.Before == nil || c.After == nil || c.Before.Kind != "DAMAGE_SHOCK" || c.After.Kind != "DAMAGE_SHOCK" ||
		c.Before.Before != 0 || c.After.Before != 0 || c.Before.After != 60 || c.After.After != 40 {
		t.Fatal(c)
	}
	base, err := dossierhistory.Generate(s, 60)
	var x, y [2]json.RawMessage
	if err != nil || json.Unmarshal(base, &x) != nil || json.Unmarshal(a.Candidate, &y) != nil || !bytes.Equal(x[0], y[0]) {
		t.Fatal("steady changed")
	}
	var old, next dossierhistory.History
	if json.Unmarshal(x[1], &old) != nil || json.Unmarshal(y[1], &next) != nil || len(next.Days) != 5 {
		t.Fatal("history shape")
	}
	for i, day := range next.Days {
		p := day.Society.State
		if p.Colony+p.Refuge+p.Transit+p.Fragment != next.Opening.Population+p.Births-p.Deaths ||
			!reflect.DeepEqual(old.Days[i].Resources, day.Resources) {
			t.Fatal("person balance or resource invariance", i)
		}
	}
	for _, alter := range []func(*Request){
		func(r *Request) { r.BaseSHA256 = a.CandidateSHA256 },
		func(r *Request) { r.Parameter = "observed.mass" },
		func(r *Request) { r.HistoryID = "steady" },
		func(r *Request) { r.New = 101 },
		func(r *Request) { r.New = r.Old },
		func(r *Request) { r.Old = 10 },
	} {
		bad := req
		alter(&bad)
		if out, err := Preview(s, bad); err == nil || out.Candidate != nil {
			t.Fatal("accepted invalid request", bad)
		}
	}
}
