package e4eco

import (
	"encoding/json"
	"math"
	"reflect"
	"testing"
)

func base() Input {
	return Input{InitialPopulation: 10, RefugeCapacity: 10, InitialPressure: 10, InitialDamage: 10,
		Policy: Policy{StressThreshold: 30, CrisisThreshold: 70, ShortfallPressure: 15, DamagePressure: 5},
		Days: []Observation{{Day: 1}}}
}

func TestIndependentRecoveryJourney(t *testing.T) {
	in := base()
	in.Days = []Observation{
		{Day: 1, Shortfall: [5]int64{0, 0, 1, 0, 0}, DamageShock: 60, RepairRequested: 50, PressureShock: 20, EvacuateRequested: 4},
		{Day: 2, RepairRequested: 70, PressureRelief: 30, ReturnRequested: 2},
		{Day: 3, EvacuateRequested: 10},
		{Day: 4, PressureShock: 80, ReturnRequested: 2},
		{Day: 5, PressureRelief: 100, ReturnRequested: 10},
	}
	r, err := Run(in)
	if err != nil {
		t.Fatal(err)
	}
	want := []DayState{
		{Day: 1, Pressure: 50, Damage: 70, Colony: 6, Refuge: 4, Stage: "CRISIS"},
		{Day: 2, Pressure: 20, Damage: 0, Colony: 8, Refuge: 2, Stage: "STABLE"},
		{Day: 3, Pressure: 20, Damage: 0, Colony: 0, Refuge: 10, Stage: "ABANDONED"},
		{Day: 4, Pressure: 100, Damage: 0, Colony: 0, Refuge: 10, Stage: "ABANDONED"},
		{Day: 5, Pressure: 0, Damage: 0, Colony: 10, Refuge: 0, Stage: "STABLE"},
	}
	if r.EvidenceClass != "SYNTHETIC" || len(r.Days) != len(want) {
		t.Fatalf("bad envelope %+v", r)
	}
	wantKinds := [][]string{
		{"SHORTFALL_OBSERVED", "DAMAGE_SHOCK", "REPAIR_BLOCKED", "PRESSURE_SHOCK", "PRESSURE_SHORTFALL", "PRESSURE_DAMAGE", "EVACUATED", "STAGE_CHANGED"},
		{"DAMAGE_REPAIRED", "PRESSURE_RELIEF", "RETURNED", "STAGE_CHANGED"},
		{"EVACUATED", "EVACUATION_LIMITED", "STAGE_CHANGED"},
		{"PRESSURE_SHOCK", "RETURN_BLOCKED"},
		{"PRESSURE_RELIEF", "RETURNED", "STAGE_CHANGED"},
	}
	nextEvent := 0
	for i, got := range r.Days {
		if got.Colony+got.Refuge != 10 {
			t.Fatalf("custody failed %+v", got)
		}
		if len(got.EventIndices) != len(wantKinds[i]) {
			t.Fatalf("day %d: unexpected event count %+v", got.Day, got.EventIndices)
		}
		for j, idx := range got.EventIndices {
			if idx != nextEvent || r.Events[idx].Kind != wantKinds[i][j] || r.Events[idx].Day != got.Day {
				t.Fatalf("event order/index mismatch: index %d event %+v", idx, r.Events[idx])
			}
			nextEvent++
		}
		got.EventIndices = nil
		if !reflect.DeepEqual(got, want[i]) {
			t.Errorf("day %d got %+v want %+v", i+1, got, want[i])
		}
	}
	if nextEvent != len(r.Events) {
		t.Fatal("orphaned events")
	}
	if r.Events[7].BeforeStage != "STABLE" || r.Events[7].AfterStage != "CRISIS" || r.Events[14].AfterStage != "ABANDONED" {
		t.Fatalf("stage transition witness wrong %+v", r.Events)
	}
	again, err := Run(in)
	if err != nil {
		t.Fatal(err)
	}
	a, _ := json.Marshal(r)
	b, _ := json.Marshal(again)
	if string(a) != string(b) {
		t.Fatal("nondeterministic output")
	}
}

func TestResourceSpecificRepairAndReturnControls(t *testing.T) {
	for idx := 0; idx < 5; idx++ {
		in := base()
		in.Days = []Observation{
			{Day: 1, EvacuateRequested: 3},
			{Day: 2, Shortfall: [5]int64{}, RepairRequested: 10, ReturnRequested: 3},
		}
		// Maximum integral shortfall is valid: only presence is relevant.
		in.Days[1].Shortfall[idx] = math.MaxInt64
		r, err := Run(in)
		if err != nil {
			t.Fatal(err)
		}
		got := r.Days[1]
		wantDamage := int64(0)
		wantPressure := int64(30) // day 1 pressure 15, day 2 +15.
		if idx == 2 || idx == 4 {
			wantDamage = 10
			wantPressure = 35 // surviving damage adds 5.
		}
		if got.Colony != 7 || got.Refuge != 3 || got.Stage != "STRAINED" ||
			got.Damage != wantDamage || got.Pressure != wantPressure {
			t.Errorf("shortfall index %d: got %+v", idx, got)
		}
	}
}

func TestStageBoundariesAndSaturation(t *testing.T) {
	cases := []struct {
		pressure, damage int64
		want             string
	}{
		{0, 0, "STABLE"}, {29, 0, "STABLE"}, {30, 0, "STRAINED"},
		{69, 0, "STRAINED"}, {70, 0, "CRISIS"}, {100, 0, "CRISIS"},
		{0, 29, "STABLE"}, {0, 30, "STRAINED"}, {0, 70, "CRISIS"},
	}
	for _, c := range cases {
		in := base()
		in.InitialPressure, in.InitialDamage = c.pressure, c.damage
		in.Policy.DamagePressure = 0
		r, err := Run(in)
		if err != nil || r.Days[0].Stage != c.want {
			t.Errorf("stage (%d %d): %+v %v", c.pressure, c.damage, r, err)
		}
	}
	in := base()
	in.InitialPressure, in.InitialDamage = 95, 95
	in.Days = []Observation{
		{Day: 1, PressureShock: 100, DamageShock: 100, Shortfall: [5]int64{1, 1, 1, 1, 1}},
		{Day: 2, PressureRelief: 100, RepairRequested: 100},
		{Day: 3, PressureRelief: 100, RepairRequested: 100},
	}
	r, err := Run(in)
	if err != nil || r.Days[0].Pressure != 100 || r.Days[0].Damage != 100 ||
		r.Days[1].Pressure != 0 || r.Days[1].Damage != 0 ||
		r.Days[2].Pressure != 0 || r.Days[2].Damage != 0 {
		t.Fatalf("score saturation failed %+v %v", r, err)
	}
}

func TestRefugeCapacityAndNoInventedPopulation(t *testing.T) {
	for _, cap := range []int64{0, 1, 9, 10, MaxPopulation} {
		in := base()
		in.RefugeCapacity = cap
		in.InitialDamage = 0
		in.Days = []Observation{{Day: 1, EvacuateRequested: MaxPopulation}, {Day: 2, ReturnRequested: MaxPopulation}}
		r, err := Run(in)
		if err != nil {
			t.Fatal(err)
		}
		wantMoved := cap
		if wantMoved > 10 {
			wantMoved = 10
		}
		if r.Days[0].Refuge != wantMoved || r.Days[0].Colony != 10-wantMoved ||
			r.Days[1].Refuge != 0 || r.Days[1].Colony != 10 {
			t.Errorf("capacity %d got %+v", cap, r)
		}
	}
}

func TestInvalidInputIsAtomic(t *testing.T) {
	cases := map[string]func(*Input){
		"empty": func(i *Input) { i.Days = nil },
		"too many days": func(i *Input) { i.Days = make([]Observation, MaxDays+1) },
		"zero population": func(i *Input) { i.InitialPopulation = 0 },
		"population overflow": func(i *Input) { i.InitialPopulation = math.MaxInt64 },
		"negative refuge": func(i *Input) { i.RefugeCapacity = -1 },
		"invalid initial pressure": func(i *Input) { i.InitialPressure = 101 },
		"invalid initial damage": func(i *Input) { i.InitialDamage = -1 },
		"zero stress": func(i *Input) { i.Policy.StressThreshold = 0 },
		"unordered thresholds": func(i *Input) { i.Policy.CrisisThreshold = i.Policy.StressThreshold },
		"large crisis": func(i *Input) { i.Policy.CrisisThreshold = 101 },
		"negative increment": func(i *Input) { i.Policy.ShortfallPressure = -1 },
		"huge damage increment": func(i *Input) { i.Policy.DamagePressure = math.MaxInt64 },
		"negative day": func(i *Input) { i.Days[0].Day = -1 },
		"duplicate day": func(i *Input) { i.Days = append(i.Days, Observation{Day: 1}) },
		"gap in days": func(i *Input) { i.Days = append(i.Days, Observation{Day: 3}) },
		"negative shortfall": func(i *Input) { i.Days[0].Shortfall[0] = -1 },
		"negative shock": func(i *Input) { i.Days[0].PressureShock = -1 },
		"huge relief": func(i *Input) { i.Days[0].PressureRelief = math.MaxInt64 },
		"huge damage": func(i *Input) { i.Days[0].DamageShock = 101 },
		"negative repair": func(i *Input) { i.Days[0].RepairRequested = -1 },
		"evac overflow": func(i *Input) { i.Days[0].EvacuateRequested = math.MaxInt64 },
		"negative return": func(i *Input) { i.Days[0].ReturnRequested = -1 },
		"conflicting transfers": func(i *Input) { i.Days[0].ReturnRequested, i.Days[0].EvacuateRequested = 1, 1 },
		"later invalid": func(i *Input) { i.Days = append(i.Days, Observation{Day: 2, DamageShock: 101}) },
	}
	for name, modify := range cases {
		t.Run(name, func(t *testing.T) {
			in := base()
			modify(&in)
			got, err := Run(in)
			if err == nil || !reflect.DeepEqual(got, Result{}) {
				t.Fatalf("expected atomic refusal got %+v %v", got, err)
			}
		})
	}
}
