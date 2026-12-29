// Package stellartrack screens tabulated stellar tracks at specified ages.
// Interpolation is a numerical scenario adapter, not stellar evolution physics.
package stellartrack

import (
	"fmt"
	"math"
	"sort"

	"github.com/SemperSupra/stellar-chronodynamics/hz"
)

const (
	PhaseAffirmed = "AFFIRMED_SINGLE_MAIN_SEQUENCE"
	PhaseUnknown = "UNKNOWN"
	PhaseUnsupported = "UNSUPPORTED"
)

// Age coordinate is log10(years); luminosity uses log10(L/Lsun).
// Missing measurements must be represented by nil, not zero.
type Point struct {
	LogAgeYears float64 `json:"log_age_years"`
	TemperatureK *float64 `json:"temperature_k"`
	LogLuminositySolar *float64 `json:"log_luminosity_solar"`
	Phase string `json:"phase"`
}
type Input struct {
	ID string `json:"id"`
	Source string `json:"source"`
	Rows []Point `json:"rows"`
	QueryLogAgeYears []float64 `json:"query_log_age_years"`
	MaxGapLogYears float64 `json:"max_gap_log_years"`
	OrbitAU *float64 `json:"orbit_au"`
}
type Sample struct {
	LogAgeYears float64 `json:"log_age_years"`
	Status string `json:"track_status"`
	Reason string `json:"reason"`
	// Bracket indices are zero-based; unavailable brackets are null.
	Left *int `json:"left_row"`
	Right *int `json:"right_row"`
	TemperatureK *float64 `json:"temperature_k"`
	LogLuminositySolar *float64 `json:"log_luminosity_solar"`
	LuminositySolar *float64 `json:"luminosity_solar"`
	Phase string `json:"phase"`
	HZ hz.Result `json:"hz_reference"`
}
type Result struct {
	ID string `json:"id"`
	Source string `json:"source_unverified_label"`
	EvidenceClass string `json:"evidence_class"`
	Samples []Sample `json:"samples"`
}

func bounded(v, lo, hi float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0) && v >= lo && v <= hi
}
func validAge(v float64) bool { return bounded(v, 0, 15) }

func (i Input) validate() error {
	if len(i.ID) == 0 || len(i.ID) > 256 || len(i.Source) == 0 || len(i.Source) > 1024 {
		return fmt.Errorf("required bounded identifier and source label")
	}
	if len(i.Rows) < 2 || len(i.Rows) > 4096 || len(i.QueryLogAgeYears) < 1 || len(i.QueryLogAgeYears) > 4096 {
		return fmt.Errorf("row/query count outside bounds")
	}
	if !bounded(i.MaxGapLogYears, 0, 15) || i.MaxGapLogYears == 0 {
		return fmt.Errorf("positive maximum log-age gap required")
	}
	if i.OrbitAU != nil && (!bounded(*i.OrbitAU, math.SmallestNonzeroFloat64, math.MaxFloat64)) {
		return fmt.Errorf("orbit must be finite and positive")
	}
	for n, r := range i.Rows {
		if !validAge(r.LogAgeYears) || n > 0 && r.LogAgeYears <= i.Rows[n-1].LogAgeYears {
			return fmt.Errorf("track rows must have strictly increasing finite log ages")
		}
		if r.TemperatureK != nil && !bounded(*r.TemperatureK, 1, 1e6) {
			return fmt.Errorf("invalid temperature at row %d", n)
		}
		if r.LogLuminositySolar != nil && !bounded(*r.LogLuminositySolar, -20, 20) {
			return fmt.Errorf("invalid log luminosity at row %d", n)
		}
		switch r.Phase {
		case PhaseAffirmed, PhaseUnknown, PhaseUnsupported:
		default: return fmt.Errorf("explicit phase required at row %d", n)
		}
	}
	for n, q := range i.QueryLogAgeYears {
		if !validAge(q) || n > 0 && q <= i.QueryLogAgeYears[n-1] {
			return fmt.Errorf("queries must have strictly increasing finite log ages")
		}
	}
	return nil
}

func interpolate(a, b *float64, w float64) *float64 {
	if a == nil || b == nil { return nil }
	v := *a*(1-w) + *b*w
	return &v
}
func pointer(v int) *int { return &v }

// Run uses linear interpolation in log-age of temperature and log-luminosity.
// No interpolation across an excessive gap or absent endpoint; phase affirmation
// must hold at both bracketing points to apply the static reference. Even that
// is a caller-provided scenario assumption, not phase verification.
func Run(in Input) (Result,error) {
	if err := in.validate(); err != nil { return Result{},err }
	out := Result{ID:in.ID, Source:in.Source, EvidenceClass:"UNVERIFIED_TRACK_INPUT_NUMERICAL_REFERENCE", Samples:make([]Sample,0,len(in.QueryLogAgeYears))}
	for _, q := range in.QueryLogAgeYears {
		s := Sample{LogAgeYears:q, Status:"UNKNOWN", Reason:"outside track; no extrapolation",Phase:PhaseUnknown}
		n := sort.Search(len(in.Rows), func(n int) bool { return in.Rows[n].LogAgeYears >= q })
		if n < len(in.Rows) && in.Rows[n].LogAgeYears == q {
			r := in.Rows[n]
			s.Left,s.Right = pointer(n),pointer(n)
			s.Status,s.Reason = "TABULATED","exact supplied row"
			s.Phase,s.TemperatureK,s.LogLuminositySolar = r.Phase,r.TemperatureK,r.LogLuminositySolar
		} else if n > 0 && n < len(in.Rows) {
			a,b := in.Rows[n-1],in.Rows[n]
			s.Left,s.Right = pointer(n-1),pointer(n)
			gap := b.LogAgeYears-a.LogAgeYears
			if gap > in.MaxGapLogYears {
				s.Reason = "bracket exceeds maximum gap"
			} else {
				w := (q-a.LogAgeYears)/gap
				s.Status,s.Reason = "INTERPOLATED","linear temperature and log-luminosity in log-age"
				s.TemperatureK = interpolate(a.TemperatureK,b.TemperatureK,w)
				s.LogLuminositySolar = interpolate(a.LogLuminositySolar,b.LogLuminositySolar,w)
				if a.Phase == b.Phase { s.Phase = a.Phase }
			}
		}
		if s.Status != "UNKNOWN" && (s.TemperatureK == nil || s.LogLuminositySolar == nil) {
			s.Status,s.Reason = "UNKNOWN","missing track field; no imputation"
		}
		if s.LogLuminositySolar != nil {
			x := math.Pow(10,*s.LogLuminositySolar)
			s.LuminositySolar = &x
		}
		h,err := hz.Evaluate(hz.Input{ID:in.ID,TemperatureK:s.TemperatureK,LuminositySolar:s.LuminositySolar,OrbitAU:in.OrbitAU,SingleMainSequence:s.Status != "UNKNOWN" && s.Phase==PhaseAffirmed})
		if err != nil { return Result{},err }
		s.HZ = h
		out.Samples = append(out.Samples,s)
	}
	return out,nil
}
