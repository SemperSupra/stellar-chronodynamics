// Package e4eco simulates bounded, explicitly fictional resilience policies.
// Its scores are dimensionless storytelling variables, not ecological physics,
// physiological limits, probabilities of death, or actual migration forecasts.
package e4eco

import "fmt"

const (
	EvidenceClass = "SYNTHETIC"
	MaxDays       = 3650
	MaxScore      = int64(100)
	MaxPopulation = int64(1_000_000_000)
)

// Policy is caller-authored fiction. StressThreshold and CrisisThreshold
// apply to both damage and pressure. The increments are per day if any
// supplied resource shortfall or nonzero damage is present.
type Policy struct {
	StressThreshold   int64 `json:"stress_threshold"`
	CrisisThreshold   int64 `json:"crisis_threshold"`
	ShortfallPressure int64 `json:"shortfall_pressure"`
	DamagePressure    int64 `json:"damage_pressure"`
}

// Observation carries external daily shortfalls in food, water, energy,
// oxygen, material order; their units are opaque to this package. Shock,
// relief and repair are requested dimensionless scores, not resource costs.
// Transfers are voluntary requests, not predicted automatic migration.
type Observation struct {
	Day               int      `json:"day"`
	Shortfall         [5]int64 `json:"shortfall"`
	PressureShock     int64    `json:"pressure_shock"`
	PressureRelief    int64    `json:"pressure_relief"`
	DamageShock       int64    `json:"damage_shock"`
	RepairRequested   int64    `json:"repair_requested"`
	EvacuateRequested int64    `json:"evacuate_requested"`
	ReturnRequested   int64    `json:"return_requested"`
}

type Input struct {
	InitialPopulation int64         `json:"initial_population"`
	RefugeCapacity    int64         `json:"refuge_capacity"`
	InitialPressure   int64         `json:"initial_pressure"`
	InitialDamage     int64         `json:"initial_damage"`
	Policy            Policy        `json:"policy"`
	Days              []Observation `json:"days"`
}

// Event records actual ordered state transitions or blocked requests. Numeric
// Before/After describe the variable identified by Kind; stage events also
// include the old and new named states. Index is zero-based in Result.Events.
type Event struct {
	Day         int    `json:"day"`
	Kind        string `json:"kind"`
	Before      int64  `json:"before"`
	After       int64  `json:"after"`
	BeforeStage string `json:"before_stage,omitempty"`
	AfterStage  string `json:"after_stage,omitempty"`
}

type DayState struct {
	Day          int    `json:"day"`
	Pressure     int64  `json:"pressure"`
	Damage       int64  `json:"damage"`
	Colony       int64  `json:"colony"`
	Refuge       int64  `json:"refuge"`
	Stage        string `json:"stage"`
	EventIndices []int  `json:"event_indices"`
}

type Result struct {
	EvidenceClass string     `json:"evidence_class"`
	Days          []DayState `json:"days"`
	Events        []Event    `json:"events"`
}

func inRange(x, min, max int64) bool { return x >= min && x <= max }
func minimum(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}
func clampScore(x int64) int64 {
	if x < 0 {
		return 0
	}
	return minimum(x, MaxScore)
}
func stage(p Policy, pressure, damage, colony int64, shortfall bool) string {
	switch {
	case colony == 0:
		return "ABANDONED"
	case pressure >= p.CrisisThreshold || damage >= p.CrisisThreshold:
		return "CRISIS"
	case shortfall || pressure >= p.StressThreshold || damage >= p.StressThreshold:
		return "STRAINED"
	default:
		return "STABLE"
	}
}

// validate all inputs before processing: no partial output on invalid input.
func validate(in Input) error {
	if !inRange(in.InitialPopulation, 1, MaxPopulation) ||
		!inRange(in.RefugeCapacity, 0, MaxPopulation) {
		return fmt.Errorf("invalid colony population or refuge capacity")
	}
	if !inRange(in.InitialPressure, 0, MaxScore) || !inRange(in.InitialDamage, 0, MaxScore) {
		return fmt.Errorf("invalid initial pressure/damage")
	}
	p := in.Policy
	if p.StressThreshold < 1 || p.CrisisThreshold <= p.StressThreshold ||
		p.CrisisThreshold > MaxScore || !inRange(p.ShortfallPressure, 0, MaxScore) ||
		!inRange(p.DamagePressure, 0, MaxScore) {
		return fmt.Errorf("invalid policy thresholds/increments")
	}
	if len(in.Days) < 1 || len(in.Days) > MaxDays {
		return fmt.Errorf("days must contain 1..%d observations", MaxDays)
	}
	for i, d := range in.Days {
		if d.Day != i+1 {
			return fmt.Errorf("day %d: require consecutive one-based observations", i+1)
		}
		for _, s := range d.Shortfall {
			if s < 0 {
				return fmt.Errorf("day %d: negative shortfall", d.Day)
			}
		}
		for _, s := range []int64{d.PressureShock, d.PressureRelief, d.DamageShock, d.RepairRequested} {
			if !inRange(s, 0, MaxScore) {
				return fmt.Errorf("day %d: invalid score request", d.Day)
			}
		}
		if !inRange(d.EvacuateRequested, 0, MaxPopulation) ||
			!inRange(d.ReturnRequested, 0, MaxPopulation) ||
			(d.EvacuateRequested > 0 && d.ReturnRequested > 0) {
			return fmt.Errorf("day %d: invalid or conflicting transfer request", d.Day)
		}
	}
	return nil
}

// Run executes, in order: shortfall observation, damage shock, permitted
// repair, pressure shock/shortfall/damage/relief, requested relocation and
// return, then stage assessment. Repair requires no energy/material
// shortfall; return requires STABLE conditions absent a population check.
// No mortality or births are modeled; relocation is a same-day custody
// transfer into a finite fictional refuge, not a logistics/transport model.
func Run(in Input) (Result, error) {
	if err := validate(in); err != nil {
		return Result{}, err
	}
	r := Result{EvidenceClass: EvidenceClass, Days: make([]DayState, 0, len(in.Days)), Events: []Event{}}
	pressure, damage := in.InitialPressure, in.InitialDamage
	colony, refuge := in.InitialPopulation, int64(0)
	oldStage := stage(in.Policy, pressure, damage, colony, false)
	for _, d := range in.Days {
		indices := []int{}
		emit := func(e Event) {
			e.Day = d.Day
			indices = append(indices, len(r.Events))
			r.Events = append(r.Events, e)
		}
		change := func(kind string, value *int64, next int64) {
			if *value != next {
				emit(Event{Kind: kind, Before: *value, After: next})
				*value = next
			}
		}
		count := int64(0)
		for _, s := range d.Shortfall {
			if s > 0 {
				count++
			}
		}
		if count > 0 {
			emit(Event{Kind: "SHORTFALL_OBSERVED", Before: 0, After: count})
		}
		change("DAMAGE_SHOCK", &damage, clampScore(damage+d.DamageShock))
		if d.RepairRequested > 0 {
			if d.Shortfall[2] > 0 || d.Shortfall[4] > 0 {
				emit(Event{Kind: "REPAIR_BLOCKED", Before: damage, After: damage})
			} else {
				change("DAMAGE_REPAIRED", &damage, clampScore(damage-d.RepairRequested))
			}
		}
		change("PRESSURE_SHOCK", &pressure, clampScore(pressure+d.PressureShock))
		if count > 0 {
			change("PRESSURE_SHORTFALL", &pressure, clampScore(pressure+in.Policy.ShortfallPressure))
		}
		if damage > 0 {
			change("PRESSURE_DAMAGE", &pressure, clampScore(pressure+in.Policy.DamagePressure))
		}
		change("PRESSURE_RELIEF", &pressure, clampScore(pressure-d.PressureRelief))

		if d.EvacuateRequested > 0 {
			moved := minimum(d.EvacuateRequested, minimum(colony, in.RefugeCapacity-refuge))
			change("EVACUATED", &colony, colony-moved)
			refuge += moved
			if moved < d.EvacuateRequested {
				emit(Event{Kind: "EVACUATION_LIMITED", Before: d.EvacuateRequested, After: moved})
			}
		}
		if d.ReturnRequested > 0 {
			// A hypothetical one-person colony evaluates environmental
			// conditions without confusing ABANDONED with an unsafe return.
			if stage(in.Policy, pressure, damage, 1, count > 0) != "STABLE" {
				emit(Event{Kind: "RETURN_BLOCKED", Before: d.ReturnRequested, After: 0})
			} else {
				moved := minimum(d.ReturnRequested, refuge)
				change("RETURNED", &colony, colony+moved)
				refuge -= moved
				if moved < d.ReturnRequested {
					emit(Event{Kind: "RETURN_LIMITED", Before: d.ReturnRequested, After: moved})
				}
			}
		}
		if colony < 0 || refuge < 0 || refuge > in.RefugeCapacity || colony+refuge != in.InitialPopulation {
			return Result{}, fmt.Errorf("day %d: population custody invariant", d.Day)
		}
		newStage := stage(in.Policy, pressure, damage, colony, count > 0)
		if newStage != oldStage {
			emit(Event{Kind: "STAGE_CHANGED", BeforeStage: oldStage, AfterStage: newStage})
		}
		r.Days = append(r.Days, DayState{
			Day: d.Day, Pressure: pressure, Damage: damage, Colony: colony,
			Refuge: refuge, Stage: newStage, EventIndices: indices,
		})
		oldStage = newStage
	}
	return r, nil
}
