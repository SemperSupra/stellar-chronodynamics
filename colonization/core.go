// Package colonization models a bounded synthetic food-supply trajectory.
// The units and timing are illustrative, not estimates of colony survival.
package colonization

import (
	"fmt"
)

// Scenario values are integer kilograms or days. Days is a simulation horizon,
// day zero is the first simulated day, and GreenhouseDay=-1 disables production.
type Scenario struct {
	ID               string `json:"id"`
	Days             int    `json:"days"`
	ColonyFood       int    `json:"colony_food"`
	SupplierFood     int    `json:"supplier_food"`
	Demand           int    `json:"demand"`
	Shipment         int    `json:"shipment"`
	DepartDay        int    `json:"depart_day"`
	ArrivalDay       int    `json:"arrival_day"`
	GreenhouseDay    int    `json:"greenhouse_day"`
	GreenhouseOutput int    `json:"greenhouse_output"`
}

// Event records each transition in the deterministic ledger. Quantity is kg
// (including unmet demand for STOCKOUT). State-change events have zero quantity.
type Event struct {
	Day      int    `json:"day"`
	Type     string `json:"type"`
	Quantity int    `json:"quantity"`
	Reason   string `json:"reason"`
}

type Result struct {
	ScenarioID        string  `json:"scenario_id"`
	Events            []Event `json:"events"`
	FinalColonyFood   int     `json:"final_colony_food"`
	FinalSupplierFood int     `json:"final_supplier_food"`
	InTransit         int     `json:"in_transit"`
	Consumed          int     `json:"consumed"`
	Unmet             int     `json:"unmet"`
	Produced          int     `json:"produced"`
	Declined          bool    `json:"declined"`
}

const (
	maxDays = 10000
	maxQuantity = 1000000
	maxDayIndex = 1000000
)

func validate(s Scenario) error {
	if s.ID == "" || len(s.ID) > 256 {
		return fmt.Errorf("scenario id must contain 1..256 bytes")
	}
	if s.Days < 1 || s.Days > maxDays {
		return fmt.Errorf("days must be in [1,%d]", maxDays)
	}
	for _, q := range []struct {
		name string
		value int
	}{
		{"colony_food", s.ColonyFood},
		{"supplier_food", s.SupplierFood},
		{"demand", s.Demand},
		{"shipment", s.Shipment},
		{"greenhouse_output", s.GreenhouseOutput},
	} {
		if q.value < 0 || q.value > maxQuantity {
			return fmt.Errorf("%s must be in [0,%d]", q.name, maxQuantity)
		}
	}
	// The zero-shipment case has no transfer; default zero dates are allowed.
	// An off-horizon departure or arrival is allowed, but not reversed time.
	if s.DepartDay < 0 || s.DepartDay > maxDayIndex ||
		s.ArrivalDay < 0 || s.ArrivalDay > maxDayIndex ||
		(s.Shipment > 0 && s.ArrivalDay <= s.DepartDay) {
		return fmt.Errorf("invalid shipment timing")
	}
	if s.Shipment > s.SupplierFood {
		return fmt.Errorf("shipment exceeds available supplier stock")
	}
	if s.GreenhouseDay < -1 || s.GreenhouseDay > maxDayIndex {
		return fmt.Errorf("invalid greenhouse_day")
	}
	// Establish that all cumulative counters and conservation operations fit into
	// the platform int, before doing arithmetic. The int64 checks are themselves
	// safe under the above independent bounds (even on 32-bit Go).
	maxInt := int64(^uint(0) >> 1)
	if int64(s.Days)*int64(s.Demand) > maxInt ||
		int64(s.ColonyFood)+int64(s.SupplierFood)+int64(s.Days)*int64(s.GreenhouseOutput) > maxInt {
		return fmt.Errorf("scenario cumulative food or demand exceeds integer range")
	}
	return nil
}

// Simulate applies time-ordered discrete transitions. Arrivals are received
// before local production, departure is charged at the supplier, then colony
// demand occurs. This ordering assigns all produce/arrival at day start.
// Decline is a reversible unmet-demand flag, not a medical survival prediction.
func Simulate(s Scenario) (Result, error) {
	if err := validate(s); err != nil {
		return Result{}, err
	}
	r := Result{
		ScenarioID: s.ID,
		Events: make([]Event, 0),
		FinalColonyFood: s.ColonyFood,
		FinalSupplierFood: s.SupplierFood,
	}
	initial := s.ColonyFood + s.SupplierFood
	emit := func(day int, kind string, quantity int, reason string) {
		r.Events = append(r.Events, Event{Day: day, Type: kind, Quantity: quantity, Reason: reason})
	}
	for day := 0; day < s.Days; day++ {
		if s.Shipment > 0 && day == s.ArrivalDay {
			if r.InTransit != s.Shipment {
				return Result{}, fmt.Errorf("shipment custody invariant failed at day %d", day)
			}
			r.FinalColonyFood += r.InTransit
			r.InTransit = 0
			emit(day, "SHIP_ARRIVE", s.Shipment, "scheduled delivery")
		}
		if s.GreenhouseDay >= 0 && day >= s.GreenhouseDay && s.GreenhouseOutput > 0 {
			r.FinalColonyFood += s.GreenhouseOutput
			r.Produced += s.GreenhouseOutput
			emit(day, "PRODUCE", s.GreenhouseOutput, "greenhouse output")
		}
		if s.Shipment > 0 && day == s.DepartDay {
			if r.InTransit != 0 || r.FinalSupplierFood < s.Shipment {
				return Result{}, fmt.Errorf("shipment departure invariant failed at day %d", day)
			}
			r.FinalSupplierFood -= s.Shipment
			r.InTransit = s.Shipment
			emit(day, "SHIP_DEPART", s.Shipment, "supplier reserves manifest")
		}
		used := s.Demand
		if r.FinalColonyFood < used {
			used = r.FinalColonyFood
		}
		r.FinalColonyFood -= used
		r.Consumed += used
		missing := s.Demand - used
		r.Unmet += missing
		emit(day, "CONSUME", used, "daily demand")
		if missing > 0 {
			emit(day, "STOCKOUT", missing, "unmet daily food demand")
			if !r.Declined {
				r.Declined = true
				emit(day, "DECLINE", 0, "unmet daily food demand")
			}
		} else if r.Declined {
			r.Declined = false
			emit(day, "RECOVER", 0, "daily food demand fully met")
		}
		if r.FinalColonyFood < 0 || r.FinalSupplierFood < 0 || r.InTransit < 0 ||
			r.FinalColonyFood+r.FinalSupplierFood+r.InTransit+r.Consumed != initial+r.Produced ||
			r.Consumed+r.Unmet != (day+1)*s.Demand {
			return Result{}, fmt.Errorf("food accounting invariant failed at day %d", day)
		}
	}
	return r, nil
}
