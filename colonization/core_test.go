package colonization

import (
	"reflect"
	"testing"
)

// These are independently calculated, explicitly fictional food-accounting
// witnesses. They make no claims about real settlement survival.
func TestTimelyResupply(t *testing.T) {
	s := Scenario{ID: "timely", Days: 8, ColonyFood: 50, SupplierFood: 100,
		Demand: 10, Shipment: 40, DepartDay: 1, ArrivalDay: 4, GreenhouseDay: -1}
	r, err := Simulate(s)
	if err != nil {
		t.Fatal(err)
	}
	assertTotals(t, s, r, 10, 60, 0, 80, 0, 0, false)
	requireEvent(t, r, "SHIP_DEPART", 1, 40)
	requireEvent(t, r, "SHIP_ARRIVE", 4, 40)
	for _, e := range r.Events {
		if e.Type == "STOCKOUT" || e.Type == "DECLINE" || e.Type == "RECOVER" {
			t.Fatalf("timely rescue incorrectly generated %s on day %d", e.Type, e.Day)
		}
	}
}

func TestDelayedResupplyAndGreenhouse(t *testing.T) {
	s := Scenario{ID: "late", Days: 12, ColonyFood: 50, SupplierFood: 100,
		Demand: 10, Shipment: 40, DepartDay: 1, ArrivalDay: 7, GreenhouseDay: 8, GreenhouseOutput: 6}
	r, err := Simulate(s)
	if err != nil {
		t.Fatal(err)
	}
	// Days 0..4 consume 50, days 5..6 miss 20, day 7 arrives
	// with 40 consumes 10, days 8..11 each add 6 and consume 10.
	assertTotals(t, s, r, 14, 60, 0, 100, 20, 24, false)
	requireEvent(t, r, "SHIP_DEPART", 1, 40)
	requireEvent(t, r, "SHIP_ARRIVE", 7, 40)
	requireEventDay(t, r, "DECLINE", 5)
	requireEventDay(t, r, "RECOVER", 7)
	requireEventDay(t, r, "STOCKOUT", 5)
	for day := 8; day <= 11; day++ {
		requireEvent(t, r, "PRODUCE", day, 6)
	}
}

func TestPendingShipmentPreservesInTransitBalance(t *testing.T) {
	s := Scenario{ID: "pending", Days: 3, ColonyFood: 30, SupplierFood: 50,
		Demand: 10, Shipment: 40, DepartDay: 1, ArrivalDay: 5, GreenhouseDay: -1}
	r, err := Simulate(s)
	if err != nil {
		t.Fatal(err)
	}
	assertTotals(t, s, r, 0, 10, 40, 30, 0, 0, false)
	requireEvent(t, r, "SHIP_DEPART", 1, 40)
	for _, e := range r.Events {
		if e.Type == "SHIP_ARRIVE" {
			t.Fatal("received future shipment before horizon")
		}
	}
}

func TestIndependentFiniteContextOracle(t *testing.T) {
	// Distinct *effective* contexts (not seed aliases). Compare actual results
	// with a simple day-indexed cumulative availability oracle, independent of
	// the candidate's internal departure/arrival implementation.
	for _, reserve := range []int{0, 10, 35} {
		for _, arrival := range []int{2, 4, 8} {
			for _, output := range []int{0, 3, 10} {
				s := Scenario{ID: "factorial", Days: 6, ColonyFood: reserve, SupplierFood: 35,
					Demand: 10, Shipment: 20, DepartDay: 1, ArrivalDay: arrival,
					GreenhouseDay: 3, GreenhouseOutput: output}
				if output == 0 {
					s.GreenhouseDay = -1
				}
				stock, consumed, unmet, produced, lastMiss := 0, 0, 0, 0, 0
				for day := 0; day < s.Days; day++ {
					available := reserve
					if day >= s.ArrivalDay {
						available += s.Shipment
					}
					if s.GreenhouseDay >= 0 && day >= s.GreenhouseDay {
						produced = (day - s.GreenhouseDay + 1) * s.GreenhouseOutput
						available += produced
					}
					stock = available - consumed
					used := s.Demand
					if stock < used {
						used = stock
					}
					consumed += used
					stock -= used
					lastMiss = s.Demand - used
					unmet += lastMiss
				}
				inTransit := 0
				if s.ArrivalDay >= s.Days {
					inTransit = s.Shipment
				}
				r, err := Simulate(s)
				if err != nil {
					t.Fatalf("context reserve=%d arrival=%d output=%d: %v", reserve, arrival, output, err)
				}
				assertTotals(t, s, r, stock, s.SupplierFood-s.Shipment, inTransit,
					consumed, unmet, produced, lastMiss > 0)
				second, err := Simulate(s)
				if err != nil || !reflect.DeepEqual(r, second) {
					t.Fatalf("nondeterministic result: reserve=%d arrival=%d output=%d", reserve, arrival, output)
				}
			}
		}
	}
}

func TestRejectInvalidScenarios(t *testing.T) {
	base := Scenario{ID: "control", Days: 8, ColonyFood: 50, SupplierFood: 100,
		Demand: 10, Shipment: 40, DepartDay: 1, ArrivalDay: 4, GreenhouseDay: -1}
	cases := map[string]func(*Scenario){
		"negative colony stock": func(s *Scenario) { s.ColonyFood = -1 },
		"negative supplier stock": func(s *Scenario) { s.SupplierFood = -1 },
		"negative demand": func(s *Scenario) { s.Demand = -1 },
		"negative shipment": func(s *Scenario) { s.Shipment = -1 },
		"overallocated supplier": func(s *Scenario) { s.SupplierFood = 39 },
		"same day shipment": func(s *Scenario) { s.ArrivalDay = s.DepartDay },
		"arrival before departure": func(s *Scenario) { s.ArrivalDay = 0 },
		"zero horizon": func(s *Scenario) { s.Days = 0 },
		"negative greenhouse production": func(s *Scenario) { s.GreenhouseDay = 2; s.GreenhouseOutput = -1 },
	}
	for name, modify := range cases {
		t.Run(name, func(t *testing.T) {
			s := base
			modify(&s)
			if _, err := Simulate(s); err == nil {
				t.Fatalf("accepted invalid input: %+v", s)
			}
		})
	}
}

func assertTotals(t *testing.T, s Scenario, r Result, colony, supplier, transit, consumed, unmet, produced int, declined bool) {
	t.Helper()
	if r.ScenarioID != s.ID || r.FinalColonyFood != colony || r.FinalSupplierFood != supplier ||
		r.InTransit != transit || r.Consumed != consumed || r.Unmet != unmet ||
		r.Produced != produced || r.Declined != declined {
		t.Fatalf("scenario %+v: totals got id=%q colony=%d supplier=%d transit=%d consumed=%d unmet=%d produced=%d declined=%v; want %q %d %d %d %d %d %d %v",
			s, r.ScenarioID, r.FinalColonyFood, r.FinalSupplierFood, r.InTransit, r.Consumed, r.Unmet, r.Produced, r.Declined,
			s.ID, colony, supplier, transit, consumed, unmet, produced, declined)
	}
	if r.FinalColonyFood+r.FinalSupplierFood+r.InTransit+r.Consumed != s.ColonyFood+s.SupplierFood+r.Produced {
		t.Fatal("material conservation violated")
	}
	if r.Consumed+r.Unmet != s.Days*s.Demand {
		t.Fatal("demand accounting violation")
	}
	last := -1
	for _, e := range r.Events {
		if e.Day < last || e.Day < 0 || e.Day >= s.Days || e.Quantity < 0 {
			t.Fatalf("malformed event ordering/range: %+v", e)
		}
		last = e.Day
	}
}

func requireEvent(t *testing.T, r Result, typ string, day, quantity int) {
	t.Helper()
	for _, e := range r.Events {
		if e.Type == typ && e.Day == day && e.Quantity == quantity {
			return
		}
	}
	t.Fatalf("missing event %s day=%d quantity=%d", typ, day, quantity)
}

func requireEventDay(t *testing.T, r Result, typ string, day int) {
	t.Helper()
	for _, e := range r.Events {
		if e.Type == typ && e.Day == day {
			return
		}
	}
	t.Fatalf("missing event %s day=%d", typ, day)
}
