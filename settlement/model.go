// Package settlement implements synthetic manifest transfer, facility
// commissioning and recipe throughput. Resource quantities are illustrative,
// not claims about the chemistry or viability of an actual habitat.
package settlement

import "fmt"

// Stock stores kg of food, water and material, kWh of usable energy, and
// labor-hours of available work. Labor and energy are budgets, not mass.
type Stock struct {
	Food int `json:"food"`
	Water int `json:"water"`
	Material int `json:"material"`
	Energy int `json:"energy"`
	Labor int `json:"labor"`
}

type Recipe struct {
	Input Stock `json:"input"`
	Output Stock `json:"output"`
}

type Scenario struct {
	ID string `json:"id"`
	Source Stock `json:"source"`
	Manifest Stock `json:"manifest"`
	Settlers int `json:"settlers"`
	SourcePeople int `json:"source_people"`
	Commission Recipe `json:"commission"`
	Production Recipe `json:"production"`
	Requested int `json:"requested"`
}

type Event struct {
	Type string `json:"type"`
	Reason string `json:"reason"`
	Quantity int `json:"quantity"`
}

type Result struct {
	ID string `json:"id"`
	Stage string `json:"stage"`
	Source Stock `json:"source"`
	Colony Stock `json:"colony"`
	Consumed Stock `json:"consumed"`
	Produced Stock `json:"produced"`
	SourcePeople int `json:"source_people"`
	ColonyPeople int `json:"colony_people"`
	Completed int `json:"completed"`
	Events []Event `json:"events"`
}

const maxValue = 1000000

// Internal fixed-size representation makes every resource participate in every
// budget check. All arithmetic is proven to fit even a 32-bit Go int.
func (s Stock) vector() [5]int {
	return [5]int{s.Food, s.Water, s.Material, s.Energy, s.Labor}
}

func stock(v [5]int) Stock {
	return Stock{Food: v[0], Water: v[1], Material: v[2], Energy: v[3], Labor: v[4]}
}

func (s Stock) fits(cost Stock) bool {
	a, b := s.vector(), cost.vector()
	for i := range a {
		if a[i] < b[i] {
			return false
		}
	}
	return true
}

func (s Stock) add(b Stock) Stock {
	a, v := s.vector(), b.vector()
	for i := range a {
		a[i] += v[i]
	}
	return stock(a)
}

func (s Stock) sub(b Stock) Stock {
	a, v := s.vector(), b.vector()
	for i := range a {
		a[i] -= v[i]
	}
	return stock(a)
}

func (s Stock) scale(n int) Stock {
	a := s.vector()
	for i := range a {
		a[i] *= n
	}
	return stock(a)
}

func validate(s Scenario) error {
	if s.ID == "" || len(s.ID) > 256 {
		return fmt.Errorf("scenario id must contain 1..256 bytes")
	}
	if s.SourcePeople < 1 || s.SourcePeople > maxValue ||
		s.Settlers < 1 || s.Settlers > s.SourcePeople ||
		s.Requested < 0 || s.Requested > maxValue {
		return fmt.Errorf("invalid people or requested quantity")
	}
	var fields = []struct {
		name string
		value Stock
	}{
		{"source", s.Source},
		{"manifest", s.Manifest},
		{"commission.input", s.Commission.Input},
		{"commission.output", s.Commission.Output},
		{"production.input", s.Production.Input},
		{"production.output", s.Production.Output},
	}
	for _, f := range fields {
		for _, x := range f.value.vector() {
			if x < 0 || x > maxValue {
				return fmt.Errorf("%s quantity outside [0,%d]", f.name, maxValue)
			}
		}
	}
	if !s.Source.fits(s.Manifest) {
		return fmt.Errorf("founding manifest exceeds source reserves")
	}
	if s.Requested > 0 && (s.Production.Input == (Stock{}) || s.Production.Output == (Stock{})) {
		return fmt.Errorf("production requires nonzero inputs and outputs")
	}
	// A hypothetical full request must fit each cumulative ledger even if a
	// shorter request would execute. Wide intermediates and a fixed maximum
	// portable int ensure the same acceptance envelope across architectures.
	const portableMax = int64(2147483647)
	sv := s.Source.vector()
	ci, co := s.Commission.Input.vector(), s.Commission.Output.vector()
	pi, po := s.Production.Input.vector(), s.Production.Output.vector()
	for i := range sv {
		if int64(sv[i])+int64(co[i])+int64(po[i])*int64(s.Requested) > portableMax ||
			int64(ci[i])+int64(pi[i])*int64(s.Requested) > portableMax {
			return fmt.Errorf("requested resource accounting exceeds portable integer range")
		}
	}
	return nil
}

// Simulate applies a single founding, atomic commissioning, and one bounded
// production allocation. Inputs are all debited before outputs are credited;
// a recipe cannot bootstrap more jobs in the same allocation from its output.
// An incomplete commission is a valid OUTPOST outcome, not a simulator error.
func Simulate(s Scenario) (Result, error) {
	if err := validate(s); err != nil {
		return Result{}, err
	}
	r := Result{
		ID: s.ID,
		Stage: "OUTPOST",
		Source: s.Source.sub(s.Manifest),
		Colony: s.Manifest,
		SourcePeople: s.SourcePeople-s.Settlers,
		ColonyPeople: s.Settlers,
		Events: []Event{{Type: "FOUND", Reason: "manifest and settlers transferred from source", Quantity: s.Settlers}},
	}
	check := func() error {
		if !r.Source.fits(Stock{}) || !r.Colony.fits(Stock{}) ||
			r.Source.add(r.Colony).add(r.Consumed) != s.Source.add(r.Produced) ||
			r.SourcePeople+r.ColonyPeople != s.SourcePeople {
			return fmt.Errorf("resource or population reconciliation failed")
		}
		return nil
	}
	if err := check(); err != nil {
		return Result{}, err
	}
	if !r.Colony.fits(s.Commission.Input) {
		r.Events = append(r.Events, Event{Type: "BLOCKED", Reason: "commissioning inputs unavailable", Quantity: 1})
		return r, nil
	}
	r.Colony = r.Colony.sub(s.Commission.Input).add(s.Commission.Output)
	r.Consumed = s.Commission.Input
	r.Produced = s.Commission.Output
	r.Stage = "COMMISSIONED"
	r.Events = append(r.Events, Event{Type: "COMMISSIONED", Reason: "commissioning inputs debited", Quantity: 1})
	if err := check(); err != nil {
		return Result{}, err
	}
	n := s.Requested
	have, inputs := r.Colony.vector(), s.Production.Input.vector()
	for i, cost := range inputs {
		if cost > 0 && have[i]/cost < n {
			n = have[i]/cost
		}
	}
	if n > 0 {
		cost, output := s.Production.Input.scale(n), s.Production.Output.scale(n)
		r.Colony = r.Colony.sub(cost).add(output)
		r.Consumed = r.Consumed.add(cost)
		r.Produced = r.Produced.add(output)
		r.Completed = n
		r.Events = append(r.Events, Event{Type: "PRODUCE", Reason: "all recipe resource inputs debited", Quantity: n})
	}
	if n < s.Requested {
		r.Events = append(r.Events, Event{Type: "BLOCKED", Reason: "production limited by available recipe inputs", Quantity: s.Requested-n})
	}
	if err := check(); err != nil {
		return Result{}, err
	}
	return r, nil
}
