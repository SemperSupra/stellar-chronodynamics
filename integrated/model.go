// Package integrated composes the frozen standalone E1 and E2 synthetic
// models into an explicit transport, founding and food-supply trajectory.
package integrated

import (
	"fmt"
	"github.com/SemperSupra/stellar-chronodynamics/colonization"
	"github.com/SemperSupra/stellar-chronodynamics/settlement"
)

// Scenario defines a finite horizon of days numbered 0..Days-1.
// Resupply times are relative to the founding arrival day. In-transit demand
// and ship losses are not modeled; founding manifest and population custody are.
type Scenario struct {
	ID              string              `json:"id"`
	Days            int                 `json:"days"`
	DepartDay       int                 `json:"depart_day"`
	ArrivalDay      int                 `json:"arrival_day"`
	Founding        settlement.Scenario `json:"founding"`
	DailyDemand     int                 `json:"daily_demand"`
	Resupply        int                 `json:"resupply"`
	ResupplyDepart  int                 `json:"resupply_depart"`
	ResupplyArrival int                 `json:"resupply_arrival"`
}

type Event struct {
	Day      int    `json:"day"`
	Type     string `json:"type"`
	Reason   string `json:"reason"`
	Quantity int    `json:"quantity"`
}

type Result struct {
	ID            string               `json:"id"`
	Stage         string               `json:"stage"`
	Source        settlement.Stock     `json:"source"`
	Colony        settlement.Stock     `json:"colony"`
	Transit       settlement.Stock     `json:"transit"`
	Consumed      settlement.Stock     `json:"consumed"`
	Produced      settlement.Stock     `json:"produced"`
	SourcePeople  int                  `json:"source_people"`
	ColonyPeople  int                  `json:"colony_people"`
	TransitPeople int                  `json:"transit_people"`
	Unmet         int                  `json:"unmet"`
	Declined      bool                 `json:"declined"`
	Events        []Event              `json:"events"`
	Stories       []colonization.Story `json:"stories"`
}

func vector(s settlement.Stock) [5]int {
	return [5]int{s.Food, s.Water, s.Material, s.Energy, s.Labor}
}

func difference(a, b settlement.Stock) settlement.Stock {
	return settlement.Stock{
		Food: a.Food-b.Food, Water: a.Water-b.Water,
		Material: a.Material-b.Material, Energy: a.Energy-b.Energy,
		Labor: a.Labor-b.Labor,
	}
}

func validateTimeline(s Scenario) error {
	if s.ID == "" || len(s.ID) > 256 || s.Days < 1 || s.Days > 10000 {
		return fmt.Errorf("invalid scenario identifier or horizon")
	}
	if s.DepartDay < 0 || s.DepartDay > 1000000 ||
		s.ArrivalDay <= s.DepartDay || s.ArrivalDay > 1000000 {
		return fmt.Errorf("invalid founding timing")
	}
	if s.ResupplyDepart < 0 || s.ResupplyDepart > 1000000 ||
		s.ResupplyArrival < 0 || s.ResupplyArrival > 1000000 ||
		(s.Resupply > 0 && s.ResupplyArrival <= s.ResupplyDepart) {
		return fmt.Errorf("invalid resupply timing")
	}
	if s.DailyDemand < 0 || s.DailyDemand > 1000000 ||
		s.Resupply < 0 || s.Resupply > 1000000 {
		return fmt.Errorf("invalid food demand or resupply amount")
	}
	if int64(s.Days)*int64(s.DailyDemand) > 2147483647 {
		return fmt.Errorf("demand ledger exceeds portable integer range")
	}
	return nil
}

// reconcile checks dimension-specific accounting, not chemical or physical
// mass conservation. The source and outputs are bounded by the donor models.
func reconcile(s Scenario, r Result, arrivalFoundingFoodConsumed int) error {
	src, col, transit := vector(r.Source), vector(r.Colony), vector(r.Transit)
	used, made, initial := vector(r.Consumed), vector(r.Produced), vector(s.Founding.Source)
	for i := range src {
		if src[i] < 0 || col[i] < 0 || transit[i] < 0 || used[i] < 0 || made[i] < 0 ||
			int64(src[i])+int64(col[i])+int64(transit[i])+int64(used[i]) != int64(initial[i])+int64(made[i]) {
			return fmt.Errorf("integrated resource reconciliation failed in dimension %d", i)
		}
	}
	if r.SourcePeople < 0 || r.ColonyPeople < 0 || r.TransitPeople < 0 ||
		r.SourcePeople+r.ColonyPeople+r.TransitPeople != s.Founding.SourcePeople {
		return fmt.Errorf("integrated population reconciliation failed")
	}
	activeDays := s.Days-s.ArrivalDay
	if activeDays < 0 { activeDays = 0 }
	if r.Unmet < 0 || r.Consumed.Food < arrivalFoundingFoodConsumed ||
		int64(r.Consumed.Food-arrivalFoundingFoodConsumed)+int64(r.Unmet) != int64(activeDays)*int64(s.DailyDemand) {
		return fmt.Errorf("integrated daily food-demand reconciliation failed")
	}
	for i, e := range r.Events {
		if e.Day < 0 || e.Day >= s.Days || (i > 0 && e.Day < r.Events[i-1].Day) {
			return fmt.Errorf("integrated event chronology failed")
		}
	}
	for _, story := range r.Stories {
		for _, idx := range story.EvidenceIndexes {
			if idx < 0 || idx >= len(r.Events) { return fmt.Errorf("invalid story evidence index") }
		}
	}
	return nil
}

// Simulate validates the complete prospective scenario through the pure donor
// models, then commits only the portions that occur within the horizon. No
// founding, commissioning, production or food demand is realized before
// arrival. Arrival-day order is DEPART (earlier day), ARRIVE, founding/recipe,
// and the daily food-supply transitions. Production is one bounded batch.
func Simulate(s Scenario) (Result, error) {
	if err := validateTimeline(s); err != nil { return Result{}, err }

	// The pure upstream simulations also serve as input validators. Their
	// hypothetical results are not observable for a pre-arrival horizon.
	founding, err := settlement.Simulate(s.Founding)
	if err != nil { return Result{}, fmt.Errorf("founding: %w", err) }
	activeDays := s.Days-s.ArrivalDay
	if activeDays < 1 { activeDays = 1 }
	food, err := colonization.Simulate(colonization.Scenario{
		ID:s.ID, Days:activeDays, ColonyFood:founding.Colony.Food,
		SupplierFood:founding.Source.Food, Demand:s.DailyDemand,
		Shipment:s.Resupply, DepartDay:s.ResupplyDepart, ArrivalDay:s.ResupplyArrival,
		GreenhouseDay:-1,
	})
	if err != nil { return Result{}, fmt.Errorf("food supply: %w", err) }

	r := Result{
		ID:s.ID, Stage:"WAITING", Source:s.Founding.Source,
		SourcePeople:s.Founding.SourcePeople,
		Events:make([]Event,0), Stories:make([]colonization.Story,0),
	}
	if s.DepartDay >= s.Days {
		return r, reconcile(s,r,0)
	}

	r.Stage = "IN_TRANSIT"
	r.Source = difference(s.Founding.Source,s.Founding.Manifest)
	r.Transit = s.Founding.Manifest
	r.SourcePeople -= s.Founding.Settlers
	r.TransitPeople = s.Founding.Settlers
	r.Events = append(r.Events,Event{s.DepartDay,"DEPART","founding manifest and settlers enter transit custody",s.Founding.Settlers})
	if s.ArrivalDay >= s.Days {
		return r, reconcile(s,r,0)
	}

	// E2 already represents the same source debit. Adopt its end state;
	// do not deduct the manifest or settlers a second time.
	r.Stage = founding.Stage
	r.Source, r.Colony = founding.Source, founding.Colony
	r.Transit = settlement.Stock{}
	r.SourcePeople, r.ColonyPeople = founding.SourcePeople, founding.ColonyPeople
	r.TransitPeople = 0
	r.Consumed, r.Produced = founding.Consumed, founding.Produced
	r.Events = append(r.Events,Event{s.ArrivalDay,"ARRIVE","founding manifest and settlers leave transit custody",s.Founding.Settlers})
	for _, event := range founding.Events {
		r.Events = append(r.Events,Event{s.ArrivalDay,event.Type,event.Reason,event.Quantity})
	}

	r.Source.Food, r.Colony.Food, r.Transit.Food = food.FinalSupplierFood, food.FinalColonyFood, food.InTransit
	r.Consumed.Food += food.Consumed
	r.Produced.Food += food.Produced
	r.Unmet, r.Declined = food.Unmet, food.Declined
	offset := len(r.Events)
	for _, e := range food.Events {
		r.Events = append(r.Events,Event{s.ArrivalDay+e.Day,e.Type,e.Reason,e.Quantity})
	}
	// Preserve the donor sifter's cautious temporal semantics. Only food
	// events are passed to it (recipe production quantity is a different
	// dimension). Shift its indexes to the actual integrated event ledger.
	for _, story := range colonization.Sift(food) {
		idxs := make([]int,len(story.EvidenceIndexes))
		for i, idx := range story.EvidenceIndexes { idxs[i] = idx+offset }
		story.EvidenceIndexes = idxs
		r.Stories = append(r.Stories,story)
	}
	return r, reconcile(s,r,founding.Consumed.Food)
}
