// Package hz implements a bounded, static stellar-flux reference screen.
// It reproduces a published 1-Earth-mass climate-model reference, not a
// determination of planetary habitability or a model of stellar evolution.
//
// Reference: Kopparapu et al. (2014), ApJL 787 L29, Eq. 4 and Table 1.
// DOI: 10.1088/2041-8205/787/2/L29.
package hz

import (
	"fmt"
	"math"
)

// Input uses explicitly optional measurements. SingleMainSequence must be
// affirmative; the static reference is not applied otherwise.
type Input struct {
	ID                 string   `json:"id"`
	TemperatureK       *float64 `json:"temperature_k"`
	LuminositySolar    *float64 `json:"luminosity_solar"`
	OrbitAU            *float64 `json:"orbit_au"`
	SingleMainSequence bool     `json:"single_main_sequence"`
}

// Result fields are nil for unavailable numerical results. UNKNOWN is a
// bounded lack of a reference classification, not a statement of habitability.
type Result struct {
	ID        string   `json:"id"`
	Status    string   `json:"status"`
	Reason    string   `json:"reason"`
	InnerFlux *float64 `json:"inner_flux"`
	OuterFlux *float64 `json:"outer_flux"`
	InnerAU   *float64 `json:"inner_au"`
	OuterAU   *float64 `json:"outer_au"`
}

const (
	MinTemperatureK = 2600.0
	MaxTemperatureK = 7200.0
)

func checkNumeric(name string, p *float64) error {
	if p == nil {
		return nil
	}
	if *p <= 0 || math.IsNaN(*p) || math.IsInf(*p, 0) {
		return fmt.Errorf("%s must be finite and positive when supplied", name)
	}
	return nil
}

// polynomial evaluates c0+c1*x+c2*x^2+c3*x^3+c4*x^4 in Horner form.
func polynomial(x float64, c [5]float64) float64 {
	return (((c[4]*x+c[3])*x+c[2])*x+c[1])*x+c[0]
}

// Evaluate applies the 1-Earth-mass runaway/maximum greenhouse reference
// limits only within the stated effective-temperature domain. No planetary
// mass, atmospheric composition, age, or biological condition is inferred.
func Evaluate(s Input) (Result, error) {
	if s.ID == "" || len(s.ID) > 256 {
		return Result{}, fmt.Errorf("invalid identifier")
	}
	if err := checkNumeric("temperature_k", s.TemperatureK); err != nil {
		return Result{}, err
	}
	if err := checkNumeric("luminosity_solar", s.LuminositySolar); err != nil {
		return Result{}, err
	}
	if err := checkNumeric("orbit_au", s.OrbitAU); err != nil {
		return Result{}, err
	}
	r := Result{ID: s.ID, Status: "UNKNOWN"}
	if !s.SingleMainSequence {
		r.Reason = "single main-sequence applicability not affirmed"
		return r, nil
	}
	if s.TemperatureK == nil || s.LuminositySolar == nil {
		r.Reason = "missing stellar temperature or luminosity"
		return r, nil
	}
	temp := *s.TemperatureK
	if temp < MinTemperatureK || temp > MaxTemperatureK {
		r.Reason = "temperature outside 2600–7200 K reference domain; no extrapolation"
		return r, nil
	}
	x := temp - 5780.0
	inner := polynomial(x, [5]float64{1.107, 1.332e-4, 1.58e-8, -8.308e-12, -1.931e-15})
	outer := polynomial(x, [5]float64{.356, 6.171e-5, 1.698e-9, -3.198e-12, -5.575e-16})
	if !(inner > outer && outer > 0) || math.IsInf(inner, 0) || math.IsInf(outer, 0) {
		return Result{}, fmt.Errorf("invalid reference flux boundaries")
	}
	// Evaluate the published radius relation directly for ordinary inputs.
	// At floating-point extremes, avoid ratio under/overflow by splitting
	// the square root (equivalent for finite positive real values).
	radius := func(flux float64) float64 {
		ratio := *s.LuminositySolar / flux
		if ratio < math.Float64frombits(0x0010000000000000) || math.IsInf(ratio, 0) {
			return math.Sqrt(*s.LuminositySolar) / math.Sqrt(flux)
		}
		return math.Sqrt(ratio)
	}
	innerAU, outerAU := radius(inner), radius(outer)
	if !(outerAU > innerAU && innerAU > 0) || math.IsInf(innerAU, 0) || math.IsInf(outerAU, 0) {
		return Result{}, fmt.Errorf("invalid reference radial boundaries")
	}
	r.InnerFlux, r.OuterFlux, r.InnerAU, r.OuterAU = &inner, &outer, &innerAU, &outerAU
	if s.OrbitAU == nil {
		r.Reason = "missing orbit; reference radii available without classification"
		return r, nil
	}
	switch {
	case *s.OrbitAU < innerAU:
		r.Status = "INSIDE_INNER_EDGE"
	case *s.OrbitAU > outerAU:
		r.Status = "OUTSIDE_OUTER_EDGE"
	default:
		r.Status = "WITHIN_REFERENCE"
	}
	r.Reason = "static 1-Earth-mass published climate reference only"
	return r, nil
}
