package settlement

import (
	"reflect"
	"testing"
)

func baseline() Scenario {
	return Scenario{ID: "baseline", Source: Stock{Food: 100, Water: 100, Material: 100, Energy: 100, Labor: 100},
		Manifest: Stock{Food: 20, Water: 20, Material: 20, Energy: 20, Labor: 20},
		Settlers: 5, SourcePeople: 40,
		Commission: Recipe{Input: Stock{Food: 2, Water: 2, Material: 2, Energy: 2, Labor: 2}, Output: Stock{Material: 1}},
		Production: Recipe{Input: Stock{Food: 3, Water: 3, Material: 3, Energy: 3, Labor: 3}, Output: Stock{Food: 5}},
		Requested: 4}
}

func TestIndependentFoundingAndCommissionAccounting(t *testing.T) {
	s := baseline()
	r, err := Simulate(s)
	if err != nil {
		t.Fatal(err)
	}
	// 20 units arrive per resource; commissioning debits 2 from each,
	// adds one Material; four jobs debit 12 each and add 20 Food.
	wantColony := Stock{Food: 26, Water: 6, Material: 7, Energy: 6, Labor: 6}
	wantConsumed := Stock{Food: 14, Water: 14, Material: 14, Energy: 14, Labor: 14}
	wantProduced := Stock{Food: 20, Material: 1}
	if r.Stage != "COMMISSIONED" || r.Completed != 4 ||
		r.Colony != wantColony || r.Consumed != wantConsumed || r.Produced != wantProduced {
		t.Fatalf("unexpected result %+v", r)
	}
	checkLedger(t, s, r)
	second, err := Simulate(s)
	if err != nil || !reflect.DeepEqual(r, second) {
		t.Fatal("simulation not deterministic")
	}
}

func TestEveryResourceCanBindProduction(t *testing.T) {
	for _, resource := range []string{"food", "water", "material", "energy", "labor"} {
		t.Run(resource, func(t *testing.T) {
			s := baseline()
			// Commission leaves 4 of the selected input; otherwise >= 18.
			// Fixed upfront capacity implies one job, regardless of outputs.
			switch resource {
			case "food":
				s.Manifest.Food = 6
			case "water":
				s.Manifest.Water = 6
			case "material":
				s.Manifest.Material = 5 // commissioning contributes one
			case "energy":
				s.Manifest.Energy = 6
			case "labor":
				s.Manifest.Labor = 6
			}
			r, err := Simulate(s)
			if err != nil {
				t.Fatal(err)
			}
			if r.Stage != "COMMISSIONED" || r.Completed != 1 {
				t.Fatalf("%s bottleneck not enforced: %+v", resource, r)
			}
			if r.Consumed != (Stock{Food: 5, Water: 5, Material: 5, Energy: 5, Labor: 5}) ||
				r.Produced != (Stock{Food: 5, Material: 1}) {
				t.Fatalf("incorrect recipe accounting: %+v", r)
			}
			checkLedger(t, s, r)
		})
	}
}

func TestCommissionBlockedIsAtomicAndProductionCannotBypass(t *testing.T) {
	s := baseline()
	s.Manifest.Water = 1 // missing one unit of required commissioning water
	r, err := Simulate(s)
	if err != nil {
		t.Fatal(err)
	}
	if r.Stage != "OUTPOST" || r.Completed != 0 || r.Colony != s.Manifest ||
		r.Consumed != (Stock{}) || r.Produced != (Stock{}) {
		t.Fatalf("commission block wrongly mutated resources or permitted production: %+v", r)
	}
	blocked := false
	for _, event := range r.Events {
		if event.Type == "BLOCKED" {
			blocked = true
		}
	}
	if !blocked {
		t.Fatal("missing BLOCKED witness")
	}
	checkLedger(t, s, r)
}

func TestCommissionedButNoProductionCapacity(t *testing.T) {
	s := baseline()
	s.Manifest.Energy = 2 // commission can occur; zero Energy for production.
	r, err := Simulate(s)
	if err != nil {
		t.Fatal(err)
	}
	if r.Stage != "COMMISSIONED" || r.Completed != 0 ||
		r.Consumed != s.Commission.Input || r.Produced != s.Commission.Output {
		t.Fatalf("wrong result for no available production energy: %+v", r)
	}
	checkLedger(t, s, r)
}

func TestNoRequestedProduction(t *testing.T) {
	s := baseline()
	s.Requested = 0
	r, err := Simulate(s)
	if err != nil {
		t.Fatal(err)
	}
	if r.Stage != "COMMISSIONED" || r.Completed != 0 {
		t.Fatalf("unexpected zero-request behavior: %+v", r)
	}
	checkLedger(t, s, r)
}

func TestIndependentEffectiveContextOracle(t *testing.T) {
	// Distinct material × energy × labor cells; a closed-form capacity
	// oracle avoids calling candidate helpers or sharing candidate arithmetic.
	for _, material := range []int{2, 6, 20} {
		for _, energy := range []int{2, 6, 20} {
			for _, labor := range []int{2, 6, 20} {
				s := baseline()
				s.Manifest.Material = material
				s.Manifest.Energy = energy
				s.Manifest.Labor = labor
				expected := 4
				for _, capacity := range []int{(material - 1) / 3, (energy - 2) / 3, (labor - 2) / 3} {
					if capacity < expected {
						expected = capacity
					}
				}
				r, err := Simulate(s)
				if err != nil {
					t.Fatal(err)
				}
				if r.Completed != expected || r.Stage != "COMMISSIONED" {
					t.Fatalf("context m=%d e=%d l=%d: completed %d want %d", material, energy, labor, r.Completed, expected)
				}
				checkLedger(t, s, r)
			}
		}
	}
}

func TestRejectInvalidInputs(t *testing.T) {
	cases := map[string]func(*Scenario){
		"empty ID": func(s *Scenario) { s.ID = "" },
		"negative source": func(s *Scenario) { s.Source.Food = -1 },
		"negative manifest": func(s *Scenario) { s.Manifest.Water = -1 },
		"oversubscribed manifest": func(s *Scenario) { s.Manifest.Material = 101 },
		"zero settlers": func(s *Scenario) { s.Settlers = 0 },
		"too many settlers": func(s *Scenario) { s.Settlers = 41 },
		"negative source people": func(s *Scenario) { s.SourcePeople = -1 },
		"negative commission input": func(s *Scenario) { s.Commission.Input.Energy = -1 },
		"negative production output": func(s *Scenario) { s.Production.Output.Labor = -1 },
		"negative request": func(s *Scenario) { s.Requested = -1 },
		"production without input": func(s *Scenario) { s.Production.Input = Stock{} },
		"production without output": func(s *Scenario) { s.Production.Output = Stock{} },
		"unbounded source stock": func(s *Scenario) { s.Source.Food = 1000001 },
		"portable ledger overflow": func(s *Scenario) { s.Requested = 1000000; s.Production.Output.Food = 1000000 },
	}
	for name, modify := range cases {
		t.Run(name, func(t *testing.T) {
			s := baseline()
			modify(&s)
			if _, err := Simulate(s); err == nil {
				t.Fatalf("accepted invalid scenario %+v", s)
			}
		})
	}
}

func stockFields(s Stock) [5]int {
	return [5]int{s.Food, s.Water, s.Material, s.Energy, s.Labor}
}

func checkLedger(t *testing.T, s Scenario, r Result) {
	t.Helper()
	if r.ID != s.ID || r.SourcePeople != s.SourcePeople-s.Settlers || r.ColonyPeople != s.Settlers ||
		r.SourcePeople+r.ColonyPeople != s.SourcePeople {
		t.Fatalf("identity/person conservation failure: %+v", r)
	}
	origin, manifest, supplier, colony := stockFields(s.Source), stockFields(s.Manifest), stockFields(r.Source), stockFields(r.Colony)
	used, made := stockFields(r.Consumed), stockFields(r.Produced)
	for i, available := range origin {
		if supplier[i] != available-manifest[i] || colony[i] < 0 ||
			used[i] < 0 || made[i] < 0 ||
			available+made[i] != supplier[i]+colony[i]+used[i] {
			t.Fatalf("resource %d accounting violation: %+v", i, r)
		}
	}
	for _, event := range r.Events {
		if event.Type == "" || event.Quantity < 0 {
			t.Fatalf("malformed event: %+v", event)
		}
	}
}
