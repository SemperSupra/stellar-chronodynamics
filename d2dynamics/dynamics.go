// Package d2dynamics provides conditional, bounded, rectilinear references.
package d2dynamics

import (
	"fmt"
	"math"
)

const MaxOffsetYears = 1000
const masRad = math.Pi / (180 * 3600000)
const kmSecPcYear = 31557600.0 / 30856775814913.673

type Position struct {
	Name          string   `json:"name"`
	SourceStatus  string   `json:"source_status"`
	RA            *float64 `json:"ra_deg"`
	Dec           *float64 `json:"dec_deg"`
	Distance      *float64 `json:"distance_pc"`
	DistanceError *float64 `json:"distance_error_pc"`
	PMRA          *float64 `json:"pmra_mas_year"`
	PMDec         *float64 `json:"pmdec_mas_year"`
	PMRAError     *float64 `json:"pmra_error_mas_year"`
	PMDecError    *float64 `json:"pmdec_error_mas_year"`
	RV            *float64 `json:"rv_km_s"`
	RVError       *float64 `json:"rv_error_km_s"`
	RVLimit       *float64 `json:"rv_limit"`
}
type Input struct {
	Positions    []Position `json:"positions"`
	Offsets      []float64  `json:"offsets_years"`
	SourceSHA256 string     `json:"source_sha256"`
}
type Vector [3]float64
type Reference struct {
	Name     string   `json:"name"`
	Status   string   `json:"status"`
	Reason   string   `json:"reason,omitempty"`
	Offset   float64  `json:"offset_years"`
	PC       *Vector  `json:"position_pc"`
	Envelope *float64 `json:"conditional_error_pc"`
}
type Pair struct {
	A        string   `json:"a"`
	B        string   `json:"b"`
	Offset   float64  `json:"offset_years"`
	Status   string   `json:"status"`
	Distance *float64 `json:"distance_pc"`
	Lower    *float64 `json:"conditional_lower_pc"`
	Upper    *float64 `json:"conditional_upper_pc"`
}
type Output struct {
	SourceSHA256 string      `json:"source_sha256"`
	Model        string      `json:"model"`
	References   []Reference `json:"references"`
	Pairs        []Pair      `json:"pairs"`
}

func valid(p *float64) bool    { return p != nil && !math.IsNaN(*p) && !math.IsInf(*p, 0) }
func errvalid(p *float64) bool { return valid(p) && *p >= 0 }
func finite(v float64) bool    { return !math.IsNaN(v) && !math.IsInf(v, 0) }
func reference(p Position, t float64) Reference {
	r := Reference{Name: p.Name, Status: "UNKNOWN", Offset: t}
	if p.SourceStatus != "UNIQUE" {
		r.Reason = "source_missing_or_conflicting"
		return r
	}
	if !valid(p.RA) || !valid(p.Dec) || !valid(p.Distance) || *p.RA < 0 || *p.RA >= 360 || math.Abs(*p.Dec) > 90 || *p.Distance <= 0 {
		r.Reason = "missing_or_invalid_position"
		return r
	}
	a, b, d := *p.RA*math.Pi/180, *p.Dec*math.Pi/180, *p.Distance
	n := Vector{math.Cos(b) * math.Cos(a), math.Cos(b) * math.Sin(a), math.Sin(b)}
	ea := Vector{-math.Sin(a), math.Cos(a), 0}
	ed := Vector{-math.Sin(b) * math.Cos(a), -math.Sin(b) * math.Sin(a), math.Cos(b)}
	var q Vector
	for i := range q {
		q[i] = d * n[i]
	}
	if t != 0 {
		if !valid(p.PMRA) || !valid(p.PMDec) || !valid(p.RV) || !valid(p.RVLimit) || *p.RVLimit != 0 {
			r.Reason = "missing_invalid_or_limited_velocity"
			return r
		}
		for i := range q {
			q[i] += t * (*p.RV*kmSecPcYear*n[i] + d*masRad*(*p.PMRA*ea[i]+*p.PMDec*ed[i]))
		}
	}
	for _, v := range q {
		if !finite(v) {
			r.Reason = "nonfinite_position"
			return r
		}
	}
	r.Status = "CONDITIONAL_LINEAR_REFERENCE"
	if t == 0 {
		r.Status = "CONDITIONAL_POSITION_REFERENCE"
	}
	r.PC = &q
	if errvalid(p.DistanceError) && *p.DistanceError < d {
		e := *p.DistanceError
		if t != 0 {
			if !errvalid(p.PMRAError) || !errvalid(p.PMDecError) || !errvalid(p.RVError) {
				return r
			}
			ta := math.Abs(t)
			x := e + ta**p.RVError*kmSecPcYear
			y := ta * masRad * (e*math.Abs(*p.PMRA) + (d+e)**p.PMRAError)
			z := ta * masRad * (e*math.Abs(*p.PMDec) + (d+e)**p.PMDecError)
			e = math.Hypot(math.Hypot(x, y), z)
		}
		if finite(e) {
			r.Envelope = &e
		}
	}
	return r
}
func Evaluate(in Input) (Output, error) {
	out := Output{SourceSHA256: in.SourceSHA256, Model: "conditional linear reference; offsets relative to assumed coeval source coordinates, not calendar epochs; no Galactic dynamics; error envelope conditional at fixed angles, not confidence interval", References: []Reference{}, Pairs: []Pair{}}
	if len(in.Positions) < 1 || len(in.Positions) > 128 || len(in.Offsets) < 1 || len(in.Offsets) > 128 {
		return out, fmt.Errorf("require 1..128 positions and offsets")
	}
	names := map[string]bool{}
	for _, p := range in.Positions {
		if p.Name == "" || names[p.Name] {
			return out, fmt.Errorf("empty or duplicate name")
		}
		names[p.Name] = true
	}
	times := map[float64]bool{}
	for _, t := range in.Offsets {
		if !finite(t) || math.Abs(t) > MaxOffsetYears || times[t] {
			return out, fmt.Errorf("invalid/duplicate offset: %v", t)
		}
		times[t] = true
		refs := make([]Reference, len(in.Positions))
		for i, p := range in.Positions {
			refs[i] = reference(p, t)
			out.References = append(out.References, refs[i])
		}
		for i, a := range refs {
			for _, b := range refs[i+1:] {
				p := Pair{A: a.Name, B: b.Name, Offset: t, Status: "UNKNOWN"}
				if a.PC != nil && b.PC != nil {
					x, y, z := (*a.PC)[0]-(*b.PC)[0], (*a.PC)[1]-(*b.PC)[1], (*a.PC)[2]-(*b.PC)[2]
					d := math.Hypot(math.Hypot(x, y), z)
					if finite(d) {
						p.Status = a.Status
						p.Distance = &d
						if a.Envelope != nil && b.Envelope != nil {
							e := *a.Envelope + *b.Envelope
							lo, hi := math.Max(0, d-e), d+e
							if finite(hi) {
								p.Lower = &lo
								p.Upper = &hi
							}
						}
					}
				}
				out.Pairs = append(out.Pairs, p)
			}
		}
	}
	return out, nil
}
