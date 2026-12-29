package e7population

import (
	"encoding/json"
	"github.com/SemperSupra/stellar-chronodynamics/e4stock"
	"github.com/SemperSupra/stellar-chronodynamics/e5society"
	"github.com/SemperSupra/stellar-chronodynamics/e6economy"
	"os"
	"reflect"
	"testing"
)

func fixture(t *testing.T) Input {
	t.Helper()
	b, err := os.ReadFile("testdata/journey.json")
	if err != nil {
		t.Fatal(err)
	}
	var in Input
	if err = json.Unmarshal(b, &in); err != nil {
		t.Fatal(err)
	}
	return in
}

func TestJourney(t *testing.T) {
	in := fixture(t)
	r, err := Run(in)
	if err != nil {
		t.Fatal(err)
	}
	wantP := [][4]int64{{4, 1, 0, 0}, {2, 1, 2, 0}, {2, 3, 0, 0}, {2, 3, 0, 0}, {2, 3, 0, 1}}
	wantW := [][4]int64{{2, 1, 0, 0}, {1, 1, 1, 0}, {1, 2, 0, 0}, {1, 2, 0, 0}, {1, 2, 0, 1}}
	for i, d := range r.Days {
		if d.AbsoluteDay != 10+i || d.Economy.Day != i+1 || d.DemandCustody.Population != wantP[i] || d.DemandCustody.Workers != wantW[i] {
			t.Fatalf("day %d: %+v", i, d.DemandCustody)
		}
		if i > 0 && d.Opening != r.Days[i-1].Society.State {
			t.Fatal("opening continuity")
		}
	}
	close := r.Days[4].Economy
	wantFood := [4]int64{8, 9, 18, 19}
	for i, l := range close.Locations {
		if l.Closing.Food != wantFood[i] {
			t.Fatalf("food %s: %d", l.ID, l.Closing.Food)
		}
	}
	if close.CombinedClosing.Food != 54 {
		t.Fatal(close.CombinedClosing)
	}
}
func TestUnpaidTransferAndRepair(t *testing.T) {
	in := fixture(t)
	in.Actions = in.Actions[:1]
	in.Actions[0].TravelPaid = false
	in.Actions[0].RepairRequested = 5
	in.Initial.Damage = 10
	r, err := Run(in)
	if err != nil {
		t.Fatal(err)
	}
	if r.Days[0].Society.State.Transit != 0 || r.Days[0].Society.State.Damage != 10 {
		t.Fatal("unpaid action treated as coupled/paid")
	}
}
func TestArrivalAndNewDepartureSameDay(t *testing.T) {
	in := fixture(t)
	in.Initial = e5society.State{Day: 9, Colony: 2, ColonyWorkers: 1, Refuge: 1, RefugeWorkers: 1, Transit: 2, TransitWorkers: 1, TransitTo: "REFUGE", TransitArrival: 10}
	in.Actions = []e5society.Action{{Day: 10, TransferTo: "COLONY", TransferRequested: 1, TransferWorkers: 1, TravelPaid: true, TravelDays: 1, RefugeCapacity: 5}, {Day: 11, RefugeCapacity: 5}}
	r, err := Run(in)
	if err != nil {
		t.Fatal(err)
	}
	if r.Days[0].DemandCustody.Population != ([4]int64{2, 3, 0, 0}) || r.Days[1].DemandCustody.Population != ([4]int64{3, 2, 0, 0}) {
		t.Fatal("arrival/departure ordering")
	}
}
func TestCargoSeparateFromResidents(t *testing.T) {
	in := fixture(t)
	in.Shipments = []e6economy.Shipment{{ID: "food", From: "colony", To: "transit", Depart: 1, Arrive: 2, Quantity: e4stock.Stock{Food: 2}}}
	r, err := Run(in)
	if err != nil {
		t.Fatal(err)
	}
	if r.Days[0].DemandCustody.Population[2] != 0 || r.Days[0].Economy.CargoInFlight.Food != 2 || r.Days[1].Economy.CargoInFlight.Food != 0 || r.Days[1].DemandCustody.Population[2] != 2 || r.Days[1].Economy.Locations[2].Closing.Food != 20 || r.Days[4].Economy.CombinedClosing.Food != 54 {
		t.Fatal("cargo/population custody or conservation")
	}
}
func TestErrorsAreAtomic(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*Input)
	}{
		{"gap", func(in *Input) { in.Actions[2].Day++ }},
		{"duplicate", func(in *Input) { in.Locations[1].ID = in.Locations[0].ID }},
		{"unknown", func(in *Input) { in.Locations[1].ID = "unknown" }},
		{"overcrowd", func(in *Input) { in.Actions[0].RefugeCapacity = 2 }},
		{"invalid workers", func(in *Input) { in.Initial.ColonyWorkers = 5 }},
		{"invalid stock", func(in *Input) { in.Locations[0].Initial.Food = -1 }},
		{"empty", func(in *Input) { in.Actions = nil }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in := fixture(t)
			c.mutate(&in)
			r, err := Run(in)
			if err == nil || !reflect.DeepEqual(r, Result{}) {
				t.Fatal("expected atomic failure")
			}
		})
	}
}
func TestDeterministicAndImmutable(t *testing.T) {
	in := fixture(t)
	before, _ := json.Marshal(in)
	a, e := Run(in)
	if e != nil {
		t.Fatal(e)
	}
	b, e := Run(in)
	if e != nil {
		t.Fatal(e)
	}
	after, _ := json.Marshal(in)
	if !reflect.DeepEqual(a, b) || string(before) != string(after) {
		t.Fatal("replay or input mutation")
	}
}
