package integrated

import (
	"reflect"
	"testing"

	"github.com/SemperSupra/stellar-chronodynamics/settlement"
)

func baseScenario() Scenario {
	return Scenario{
		ID: "synthetic-integrated", Days: 10, DepartDay: 1, ArrivalDay: 3,
		Founding: settlement.Scenario{
			ID: "founding", Source: settlement.Stock{Food: 100, Water: 100, Material: 100, Energy: 100, Labor: 100},
			Manifest: settlement.Stock{Food: 10, Water: 20, Material: 20, Energy: 20, Labor: 20},
			SourcePeople: 12, Settlers: 4, Requested: 2,
			Commission: settlement.Recipe{Input: settlement.Stock{Water: 2, Material: 2, Energy: 2, Labor: 2}, Output: settlement.Stock{Material: 1}},
			Production: settlement.Recipe{Input: settlement.Stock{Water: 3, Material: 3, Energy: 3, Labor: 3}, Output: settlement.Stock{Food: 5}},
		},
		DailyDemand: 10, Resupply: 30, ResupplyDepart: 1, ResupplyArrival: 4,
	}
}

func stockDims(stock settlement.Stock) [5]int {
	return [5]int{stock.Food, stock.Water, stock.Material, stock.Energy, stock.Labor}
}

func checkReceipt(t *testing.T, s Scenario, r Result) {
	t.Helper()
	initial, source, colony, transit := stockDims(s.Founding.Source), stockDims(r.Source), stockDims(r.Colony), stockDims(r.Transit)
	consumed, produced := stockDims(r.Consumed), stockDims(r.Produced)
	for i := range initial {
		if source[i] < 0 || colony[i] < 0 || transit[i] < 0 || consumed[i] < 0 || produced[i] < 0 ||
			initial[i]+produced[i] != source[i]+colony[i]+transit[i]+consumed[i] {
			t.Fatalf("quantity[%d] invariant failed: %+v", i, r)
		}
	}
	if r.SourcePeople < 0 || r.ColonyPeople < 0 || r.TransitPeople < 0 ||
		r.SourcePeople+r.ColonyPeople+r.TransitPeople != s.Founding.SourcePeople {
		t.Fatalf("population custody failed: %+v", r)
	}
	last := -1
	for _, e := range r.Events {
		if e.Day < 0 || e.Day >= s.Days || e.Day < last || e.Quantity < 0 {
			t.Fatalf("event outside the chronological horizon: %+v", e)
		}
		last = e.Day
	}
	for _, story := range r.Stories {
		for _, idx := range story.EvidenceIndexes {
			if idx < 0 || idx >= len(r.Events) {
				t.Fatalf("story evidence index %d invalid for %d events", idx, len(r.Events))
			}
		}
	}
	second, err := Simulate(s)
	if err != nil || !reflect.DeepEqual(r, second) {
		t.Fatalf("deterministic replay failed: %v", err)
	}
}

func checkEvent(t *testing.T, r Result, typ string, day int) {
	t.Helper()
	for _, e := range r.Events {
		if e.Type == typ && e.Day == day {
			return
		}
	}
	t.Fatalf("missing %s event at day %d in %+v", typ, day, r.Events)
}

func TestIndependentIntegratedRecovery(t *testing.T) {
	s := baseScenario()
	r, err := Simulate(s)
	if err != nil {
		t.Fatal(err)
	}
	// Day 3 founding: 10 food manifest + 10 produced, then seven demand days.
	// 20 consumed days 3,4; short days 5,6; 30 received and consumed days 7..9.
	wantSource := settlement.Stock{Food: 60, Water: 80, Material: 80, Energy: 80, Labor: 80}
	wantColony := settlement.Stock{Food: 0, Water: 12, Material: 13, Energy: 12, Labor: 12}
	wantConsumed := settlement.Stock{Food: 50, Water: 8, Material: 8, Energy: 8, Labor: 8}
	wantProduced := settlement.Stock{Food: 10, Material: 1}
	if r.Stage != "COMMISSIONED" || r.Source != wantSource || r.Colony != wantColony ||
		r.Consumed != wantConsumed || r.Produced != wantProduced || r.Transit != (settlement.Stock{}) ||
		r.Unmet != 20 || r.Declined || r.ColonyPeople != 4 || r.SourcePeople != 8 || r.TransitPeople != 0 {
		t.Fatalf("wrong integrated witness %+v", r)
	}
	checkEvent(t, r, "DEPART", 1)
	checkEvent(t, r, "ARRIVE", 3)
	checkEvent(t, r, "FOUND", 3)
	checkEvent(t, r, "COMMISSIONED", 3)
	checkEvent(t, r, "PRODUCE", 3)
	checkEvent(t, r, "DECLINE", 5)
	checkEvent(t, r, "SHIP_DEPART", 4)
	checkEvent(t, r, "SHIP_ARRIVE", 7)
	checkEvent(t, r, "RECOVER", 7)
	matched := false
	for _, story := range r.Stories {
		if story.Pattern != "decline-recovery" {
			continue
		}
		matched = true
		if len(story.EvidenceIndexes) != 3 {
			t.Fatalf("unexpected recovery evidence %v", story)
		}
		for i, typ := range []string{"DECLINE", "SHIP_ARRIVE", "RECOVER"} {
			idx := story.EvidenceIndexes[i]
			if idx < 0 || idx >= len(r.Events) || r.Events[idx].Type != typ {
				t.Fatalf("story reference not correctly shifted: %+v events=%+v", story, r.Events)
			}
		}
	}
	if !matched {
		t.Fatal("decline-recovery witness absent")
	}
	checkReceipt(t, s, r)
}

func TestIndependentFoundingCustodyCuts(t *testing.T) {
	for _, tc := range []struct {
		days int
		stage string
		departed bool
	}{
		{1, "WAITING", false}, // departure at day 1 is outside horizon
		{2, "IN_TRANSIT", true},
		{3, "IN_TRANSIT", true}, // arrival at day 3 is outside horizon
	} {
		s := baseScenario()
		s.Days = tc.days
		r, err := Simulate(s)
		if err != nil {
			t.Fatal(err)
		}
		wantSource, wantTransit, wantSourcePeople, wantTransitPeople := s.Founding.Source, settlement.Stock{}, 12, 0
		if tc.departed {
			wantSource = settlement.Stock{Food: 90, Water: 80, Material: 80, Energy: 80, Labor: 80}
			wantTransit = s.Founding.Manifest
			wantSourcePeople, wantTransitPeople = 8, 4
		}
		if r.Stage != tc.stage || r.Source != wantSource || r.Transit != wantTransit || r.Colony != (settlement.Stock{}) ||
			r.SourcePeople != wantSourcePeople || r.TransitPeople != wantTransitPeople || r.ColonyPeople != 0 ||
			r.Consumed != (settlement.Stock{}) || r.Produced != (settlement.Stock{}) || r.Unmet != 0 || r.Declined {
			t.Fatalf("horizon %d wrong founding custody: %+v", tc.days, r)
		}
		if tc.departed { checkEvent(t, r, "DEPART", 1) } else if len(r.Events) != 0 { t.Fatalf("unexpected waiting event %+v", r.Events) }
		for _, ev := range r.Events {
			switch ev.Type {
			case "ARRIVE", "FOUND", "COMMISSIONED", "PRODUCE", "CONSUME", "STOCKOUT", "SHIP_ARRIVE", "RECOVER":
				t.Fatalf("pre-arrival event is invalid: %+v", ev)
			}
		}
		checkReceipt(t, s, r)
	}
}

func TestIndependentBlockedCommissionAndResupplyCustody(t *testing.T) {
	s := baseScenario()
	s.Founding.Manifest.Water = 1 // less than commissioning input 2; atomic block
	s.Days = 5 // days 3,4 demand, resupply depart day 4, arrive day 7 outside horizon
	r, err := Simulate(s)
	if err != nil {
		t.Fatal(err)
	}
	if r.Stage != "OUTPOST" || r.Colony != (settlement.Stock{Water: 1, Material: 20, Energy: 20, Labor: 20}) ||
		r.Transit != (settlement.Stock{Food: 30}) || r.Consumed != (settlement.Stock{Food: 10}) ||
		r.Produced != (settlement.Stock{}) || r.Unmet != 10 || !r.Declined ||
		r.Source != (settlement.Stock{Food: 60, Water: 99, Material: 80, Energy: 80, Labor: 80}) {
		t.Fatalf("wrong blocked/in-transit witness %+v", r)
	}
	checkEvent(t, r, "FOUND", 3)
	checkEvent(t, r, "BLOCKED", 3)
	checkEvent(t, r, "SHIP_DEPART", 4)
	for _, e := range r.Events {
		if e.Type == "COMMISSIONED" || e.Type == "PRODUCE" || e.Type == "SHIP_ARRIVE" {
			t.Fatalf("illegal commissioning, production or arrival observed: %+v", e)
		}
	}
	checkReceipt(t, s, r)
}

func TestIndependentTimingContextGrid(t *testing.T) {
	// Distinct horizons, arrival days and demand rates; independent arithmetic
	// uses daily cumulative food availability, not donor functions.
	for _, horizon := range []int{2, 5, 12} {
		for _, arrival := range []int{2, 4, 8} {
			for _, demand := range []int{0, 7, 11} {
				s := baseScenario()
				s.Days, s.ArrivalDay, s.DailyDemand = horizon, arrival, demand
				r, err := Simulate(s)
				if err != nil {
					t.Fatalf("horizon=%d arrival=%d demand=%d: %v", horizon, arrival, demand, err)
				}
				if arrival >= horizon {
					if r.Stage != "IN_TRANSIT" || r.Transit != s.Founding.Manifest || r.Unmet != 0 || r.ColonyPeople != 0 {
						t.Fatalf("unexpected in-transit case %+v", r)
					}
				} else {
					stock, consumed, unmet, lastMiss := 20, 0, 0, 0
					for day := arrival; day < horizon; day++ {
						in := 20
						if day >= arrival+4 {
							in += 30
						}
						stock = in-consumed
						used := demand
						if stock < used { used = stock }
						consumed += used
						stock -= used
						lastMiss = demand-used
						unmet += lastMiss
					}
					source, transit := 90, 0
					if arrival+1 < horizon {
						source -= 30
						if arrival+4 >= horizon { transit = 30 }
					}
					if r.Stage != "COMMISSIONED" || r.Colony.Food != stock || r.Source.Food != source ||
						r.Transit.Food != transit || r.Consumed.Food != consumed ||
						r.Unmet != unmet || r.Declined != (lastMiss > 0) || r.ColonyPeople != 4 {
						t.Fatalf("timing case horizon=%d arrival=%d demand=%d: got %+v; want colony food=%d source=%d transit=%d used=%d unmet=%d declined=%v", horizon, arrival, demand, r, stock, source, transit, consumed, unmet, lastMiss > 0)
					}
				}
				checkReceipt(t, s, r)
			}
		}
	}
}

func TestRejectInvalidIntegratedScenarios(t *testing.T) {
	for name, modify := range map[string]func(*Scenario){
		"empty ID": func(s *Scenario){s.ID = ""},
		"zero horizon": func(s *Scenario){s.Days = 0},
		"negative departure": func(s *Scenario){s.DepartDay = -1},
		"arrival before departure": func(s *Scenario){s.ArrivalDay = 0},
		"same-day founding": func(s *Scenario){s.ArrivalDay = s.DepartDay},
		"negative demand": func(s *Scenario){s.DailyDemand = -1},
		"negative resupply": func(s *Scenario){s.Resupply = -1},
		"resupply arrival before departure": func(s *Scenario){s.ResupplyArrival = 0},
		"resupply exceeds residual stock": func(s *Scenario){s.Resupply = 91},
		"negative founding manifest": func(s *Scenario){s.Founding.Manifest.Food = -1},
		"founding oversubscribes stock": func(s *Scenario){s.Founding.Manifest.Water = 101},
		"founding oversubscribes population": func(s *Scenario){s.Founding.Settlers = 13},
	}{
		t.Run(name,func(t *testing.T){
			s := baseScenario()
			modify(&s)
			if _,err := Simulate(s); err == nil { t.Fatalf("accepted invalid scenario %+v",s) }
		})
	}
}
