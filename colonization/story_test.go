package colonization

import (
	"reflect"
	"strings"
	"testing"
)

func TestSiftRecoveryAssociation(t *testing.T) {
	r := Result{ScenarioID: "delayed-resupply", Events: []Event{
		{Day: 0, Type: "SHIP_DEPART", Quantity: 10},
		{Day: 2, Type: "STOCKOUT", Quantity: 5},
		{Day: 2, Type: "DECLINE"},
		{Day: 3, Type: "SHIP_ARRIVE", Quantity: 10},
		{Day: 3, Type: "PRODUCE", Quantity: 4},
		{Day: 3, Type: "RECOVER"},
		{Day: 4, Type: "SHIP_ARRIVE", Quantity: 5},
	}}
	s := Sift(r)
	if len(s) != 1 || s[0].Pattern != "decline-recovery" || s[0].Status != "OBSERVED_IN_SYNTHETIC_LEDGER" ||
		!reflect.DeepEqual(s[0].EvidenceIndexes, []int{2, 3, 4, 5}) {
		t.Fatalf("unexpected match: %+v", s)
	}
	if !strings.Contains(s[0].Limitations[1], "temporal association only") {
		t.Fatalf("missing causal limitation: %+v", s)
	}
	if again := Sift(r); !reflect.DeepEqual(s, again) {
		t.Fatal("sifting must be deterministic")
	}
}

func TestSiftNoRescueAttribution(t *testing.T) {
	r := Result{Events: []Event{
		{Day: 0, Type: "SHIP_ARRIVE", Quantity: 10},
		{Day: 1, Type: "DECLINE"},
		{Day: 2, Type: "RECOVER"},
		{Day: 3, Type: "SHIP_ARRIVE", Quantity: 5},
	}}
	got := Sift(r)
	if len(got) != 1 || !reflect.DeepEqual(got[0].EvidenceIndexes, []int{1, 2}) ||
		strings.Contains(got[0].Summary, "Delivery") {
		t.Fatalf("false rescue match: %+v", got)
	}
}

func TestSiftUnknownAndUnresolved(t *testing.T) {
	cases := []struct{
		name string
		events []Event
		pattern, status string
	}{
		{"empty", nil, "insufficient-ledger","UNKNOWN"},
		{"recovery only", []Event{{Day: 3, Type: "RECOVER"}}, "unmatched-recovery","UNKNOWN"},
		{"order inversion", []Event{{Day: 3, Type: "DECLINE"},{Day: 2, Type: "RECOVER"}}, "invalid-chronology","UNKNOWN"},
		{"decline without recovery", []Event{{Day: 3, Type: "DECLINE"}}, "unresolved-decline","OBSERVED_IN_SYNTHETIC_LEDGER"},
		{"delivery without decline", []Event{{Day: 3, Type: "SHIP_ARRIVE",Quantity: 4}}, "delivery-observed","OBSERVED_IN_SYNTHETIC_LEDGER"},
		{"unknown event", []Event{{Day: 3, Type: "OTHER"}}, "no-matched-pattern","UNKNOWN"},
		{"zero quantity delivery", []Event{{Day: 3, Type: "SHIP_ARRIVE",Quantity: 0}}, "no-matched-pattern","UNKNOWN"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := Sift(Result{Events:tc.events})
			if len(got)!=1 || got[0].Pattern!=tc.pattern || got[0].Status!=tc.status {
				t.Fatalf("got %+v", got)
			}
			for _, i:=range got[0].EvidenceIndexes {
				if i<0 || i>=len(tc.events) { t.Fatalf("invalid evidence index %d",i) }
			}
		})
	}
}
