package d2dynamics

import (
	"math"
	"testing"
)

func f(x float64) *float64 { return &x }
func fixture() Position {
	return Position{Name: "a", SourceStatus: "UNIQUE", RA: f(0), Dec: f(0), Distance: f(10), DistanceError: f(0.2), PMRA: f(100), PMDec: f(-100), PMRAError: f(1), PMDecError: f(1), RV: f(20), RVError: f(1), RVLimit: f(0)}
}
func TestLinear(t *testing.T) {
	a := fixture()
	b := fixture()
	b.Name = "b"
	b.RA = f(90)
	o, e := Evaluate(Input{Positions: []Position{a, b}, Offsets: []float64{-1000, 0, 1000}})
	if e != nil {
		t.Fatal(e)
	}
	if len(o.Pairs) != 3 || len(o.References) != 6 {
		t.Fatal("row count")
	}
	r := o.References[4]
	if r.PC == nil || math.Abs((*r.PC)[0]-(10+1000*20*kmSecPcYear)) > 1e-12 || (*r.PC)[1] <= 0 || (*r.PC)[2] >= 0 || r.Envelope == nil || *r.Envelope <= 0.2 {
		t.Fatal(r)
	}
	if math.Abs(*o.Pairs[1].Distance-math.Sqrt(200)) > 1e-12 {
		t.Fatal(o.Pairs[1])
	}
}
func TestUnknown(t *testing.T) {
	a := fixture()
	a.RV = nil
	b := fixture()
	b.Name = "b"
	b.SourceStatus = "CONFLICTING"
	o, e := Evaluate(Input{Positions: []Position{a, b}, Offsets: []float64{0, 1}})
	if e != nil {
		t.Fatal(e)
	}
	if o.References[0].PC == nil || o.References[1].PC != nil || o.References[2].PC != nil || o.Pairs[0].Distance != nil {
		t.Fatal(o)
	}
	if _, e = Evaluate(Input{Positions: []Position{a}, Offsets: []float64{1001}}); e == nil {
		t.Fatal("accepted out-of-range")
	}
	a = fixture()
	a.PMRAError = nil
	if r := reference(a, 1); r.PC == nil || r.Envelope != nil {
		t.Fatal(r)
	}
	a.RVLimit = f(1)
	if r := reference(a, 1); r.PC != nil {
		t.Fatal(r)
	}
}
