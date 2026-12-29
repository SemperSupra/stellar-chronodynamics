// Package e7population derives a four-location economy schedule from a
// continuous society trajectory rather than independently scripted demand.
package e7population

import (
	"fmt"
	"github.com/SemperSupra/stellar-chronodynamics/e4stock"
	"github.com/SemperSupra/stellar-chronodynamics/e5society"
	"github.com/SemperSupra/stellar-chronodynamics/e6economy"
)

var locationIDs = [4]string{"colony", "refuge", "transit", "fragment"}

type Location struct {
	ID          string          `json:"id"`
	Initial     e4stock.Stock   `json:"initial"`
	PerPerson   e4stock.Stock   `json:"per_person"`
	Maintenance e4stock.Stock   `json:"maintenance"`
	Recipe      *e4stock.Recipe `json:"recipe,omitempty"`
}
type Input struct {
	Initial   e5society.State      `json:"initial"`
	Actions   []e5society.Action   `json:"actions"`
	Locations []Location           `json:"locations"`
	Tech      []e4stock.Technology `json:"tech"`
	Shipments []e6economy.Shipment `json:"shipments"`
}

// Custody arrays are always ordered colony, refuge, transit, fragment.
type Custody struct {
	Population [4]int64 `json:"population"`
	Workers    [4]int64 `json:"workers"`
}
type Day struct {
	AbsoluteDay   int              `json:"absolute_day"`
	Opening       e5society.State  `json:"opening"`
	DemandCustody Custody          `json:"demand_custody"`
	Society       e5society.Result `json:"society"`
	Economy       e6economy.Day    `json:"economy"`
}
type Result struct {
	EvidenceClass string           `json:"evidence_class"`
	Days          []Day            `json:"days"`
	Economy       e6economy.Result `json:"economy"`
	Limitation    string           `json:"limitation"`
}

func custody(s e5society.State) Custody {
	return Custody{
		[4]int64{s.Colony, s.Refuge, s.Transit, s.Fragment},
		[4]int64{s.ColonyWorkers, s.RefugeWorkers, s.TransitWorkers, s.FragmentWorkers},
	}
}

func index(id string) int {
	for i, name := range locationIDs {
		if name == id {
			return i
		}
	}
	return -1
}

// demand derives the momentary demand state before end-of-day demographics,
// fragmentation and departure. Due arrivals are verified against actual E5
// events; neither person movements nor closing states are reimplemented.
func demand(s e5society.State, a e5society.Action, r e5society.Result) (Custody, error) {
	c := custody(s)
	if s.Transit > 0 && s.TransitArrival == a.Day {
		dst := 0
		kind := "ARRIVE_COLONY"
		if s.TransitTo == "REFUGE" {
			dst = 1
			kind = "ARRIVE_REFUGE"
		}
		if len(r.Events) == 0 || r.Events[0].Kind != kind || r.Events[0].Day != a.Day ||
			r.Events[0].Before != c.Population[dst] || r.Events[0].After != c.Population[dst]+s.Transit {
			return Custody{}, fmt.Errorf("E5 due arrival evidence mismatch")
		}
		c.Population[dst] += c.Population[2]
		c.Workers[dst] += c.Workers[2]
		c.Population[2] = 0
		c.Workers[2] = 0
	} else if len(r.Events) > 0 && (r.Events[0].Kind == "ARRIVE_REFUGE" || r.Events[0].Kind == "ARRIVE_COLONY") {
		return Custody{}, fmt.Errorf("E5 unexpected arrival")
	}
	return c, nil
}

// Run executes bounded E5 actions on one continuous state, projects one
// population/worker custody snapshot per day, then runs the frozen E6 economy
// with those schedules. All E6 technology and cargo dates are relative offsets
// (first Action=day 1). Errors return no partial trajectories.
func Run(in Input) (Result, error) {
	n := len(in.Actions)
	if n < 1 || n > e6economy.MaxDays || len(in.Locations) != 4 {
		return Result{}, fmt.Errorf("input bounds")
	}
	econ := e6economy.Input{Days: n, Tech: in.Tech, Shipments: in.Shipments, Locations: make([]e6economy.Location, 4)}
	seen := [4]bool{}
	for _, l := range in.Locations {
		i := index(l.ID)
		if i < 0 || seen[i] {
			return Result{}, fmt.Errorf("invalid or duplicate location")
		}
		seen[i] = true
		econ.Locations[i] = e6economy.Location{ID: l.ID, Initial: l.Initial, PerPerson: l.PerPerson,
			Maintenance: l.Maintenance, Recipe: l.Recipe, Population: make([]int64, n), Workers: make([]int64, n)}
	}
	days := make([]Day, n)
	state := in.Initial
	for d, a := range in.Actions {
		r, err := e5society.Step(state, a)
		if err != nil {
			return Result{}, fmt.Errorf("society offset %d: %w", d+1, err)
		}
		c, err := demand(state, a, r)
		if err != nil {
			return Result{}, err
		}
		for i := range locationIDs {
			econ.Locations[i].Population[d] = c.Population[i]
			econ.Locations[i].Workers[d] = c.Workers[i]
		}
		days[d] = Day{AbsoluteDay: a.Day, Opening: state, DemandCustody: c, Society: r}
		state = r.State
	}
	er, err := e6economy.Run(econ)
	if err != nil {
		return Result{}, fmt.Errorf("economy: %w", err)
	}
	if len(er.Days) != n {
		return Result{}, fmt.Errorf("economy horizon mismatch")
	}
	for d, ed := range er.Days {
		if len(ed.Locations) != 4 || ed.Day != d+1 {
			return Result{}, fmt.Errorf("economy chronology mismatch")
		}
		for i, l := range ed.Locations {
			if l.ID != locationIDs[i] || l.Population != days[d].DemandCustody.Population[i] || l.Workers != days[d].DemandCustody.Workers[i] {
				return Result{}, fmt.Errorf("economy custody mismatch")
			}
		}
		days[d].Economy = ed
	}
	return Result{EvidenceClass: "SYNTHETIC", Days: days, Economy: er,
		Limitation: "Single continuous E5 society state supplies E6 demand; due arrivals consume at destination on arrival day; births, deaths, maturation, fragmentation and departures affect demand from the next day. E5 repair/travel paid receipts are external scenario assertions, not E6 debits; E6 maintenance is distinct, not proof of those receipts. No resource feasibility gate on E5 actions or demographic feedback from shortfalls; resident transit stocks and cargo-in-flight remain distinct. All quantities are fictional tokens."}, nil
}
