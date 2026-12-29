package hz

import (
	"math"
	"testing"
)

func oraclePtr(value float64) *float64 { return &value }

func oracleInput(t, l, a float64) Input {
	return Input{ID: "ref", TemperatureK: oraclePtr(t), LuminositySolar: oraclePtr(l), OrbitAU: oraclePtr(a), SingleMainSequence: true}
}

func oracleClose(t *testing.T, label string, got *float64, want float64) {
	t.Helper()
	if got == nil || math.IsNaN(*got) || math.IsInf(*got,0) || math.Abs(*got-want) > 1e-12*math.Max(1,math.Abs(want)) {
		t.Fatalf("%s got %v want %.16g",label,got,want)
	}
}

// Independently evaluate each published polynomial term by direct integer powers.
// This deliberately is not the candidate's Horner evaluation.
func oracleFlux(temperature float64) (float64, float64) {
	x := temperature-5780.0
	i := 1.107 + 1.332e-4*x + 1.58e-8*math.Pow(x,2) - 8.308e-12*math.Pow(x,3) - 1.931e-15*math.Pow(x,4)
	o := .356 + 6.171e-5*x + 1.698e-9*math.Pow(x,2) - 3.198e-12*math.Pow(x,3) - 5.575e-16*math.Pow(x,4)
	return i,o
}

func TestIndependentSolarReferenceAndLuminosityScaling(t *testing.T) {
	// At Teff=5780 each temperature correction vanishes; radii follow sqrt(L/S).
	for _, l := range []float64{.01,1,4,16} {
		in := oracleInput(5780,l,math.Sqrt(l))
		r,err := Evaluate(in)
		if err != nil {t.Fatal(err)}
		if r.ID != in.ID || r.Status != "WITHIN_REFERENCE" {
			t.Fatalf("unexpected result %+v",r)
		}
		oracleClose(t,"inner flux",r.InnerFlux,1.107)
		oracleClose(t,"outer flux",r.OuterFlux,.356)
		oracleClose(t,"inner radius",r.InnerAU,math.Sqrt(l/1.107))
		oracleClose(t,"outer radius",r.OuterAU,math.Sqrt(l/.356))
	}
}

func TestIndependentPolynomialGrid(t *testing.T) {
	// Numerically exercise both endpoints, the tabulation origin and intermediate
	// stellar temperatures across four distinct luminosity scales. No stellar
	// evolution or climate is inferred from this algebraic reference grid.
	for _, temp := range []float64{2600,3500,4580,5780,6500,7200} {
		i,o := oracleFlux(temp)
		if !(i>o && o>0) {t.Fatalf("invalid independent coefficients %g %g",i,o)}
		for _, l := range []float64{.001,.13,1.0,12.0} {
			r,err := Evaluate(oracleInput(temp,l,1))
			if err != nil {t.Fatalf("T=%g L=%g: %v",temp,l,err)}
			oracleClose(t,"inner flux",r.InnerFlux,i)
			oracleClose(t,"outer flux",r.OuterFlux,o)
			oracleClose(t,"inner radius",r.InnerAU,math.Sqrt(l/i))
			oracleClose(t,"outer radius",r.OuterAU,math.Sqrt(l/o))
		}
	}
}

func TestIndependentInclusiveEdges(t *testing.T) {
	inner := math.Sqrt(1/1.107)
	outer := math.Sqrt(1/.356)
	for _, tc := range []struct{orbit float64; status string}{
		{inner*(1-1e-8),"INSIDE_INNER_EDGE"},
		{inner,"WITHIN_REFERENCE"},
		{1,"WITHIN_REFERENCE"},
		{outer,"WITHIN_REFERENCE"},
		{outer*(1+1e-8),"OUTSIDE_OUTER_EDGE"},
	}{
		r,err:=Evaluate(oracleInput(5780,1,tc.orbit))
		if err!=nil || r.Status!=tc.status {
			t.Fatalf("orbit %.16g status %q err %v, want %q",tc.orbit,r.Status,err,tc.status)
		}
	}
}

func TestUnsupportedOrUnknownReferenceCases(t *testing.T) {
	for name, modify := range map[string]func(*Input){
		"missing effective temperature": func(in *Input){in.TemperatureK=nil},
		"missing luminosity": func(in *Input){in.LuminositySolar=nil},
		"missing orbit": func(in *Input){in.OrbitAU=nil},
		"cooler than range": func(in *Input){in.TemperatureK=oraclePtr(2599.9)},
		"hotter than range": func(in *Input){in.TemperatureK=oraclePtr(7200.1)},
		"not admitted single main sequence": func(in *Input){in.SingleMainSequence=false},
	}{
		t.Run(name,func(t *testing.T){
			in:=oracleInput(5780,1,1)
			modify(&in)
			r,err:=Evaluate(in)
			if err!=nil || r.Status!="UNKNOWN" || r.Reason=="" {
				t.Fatalf("not explicitly unknown: result=%+v err=%v",r,err)
			}
		})
	}
}

func TestRejectInvalidPhysicalInputs(t *testing.T) {
	for name, modify := range map[string]func(*Input){
		"zero temperature": func(in *Input){in.TemperatureK=oraclePtr(0)},
		"negative temperature": func(in *Input){in.TemperatureK=oraclePtr(-1)},
		"zero luminosity": func(in *Input){in.LuminositySolar=oraclePtr(0)},
		"negative luminosity": func(in *Input){in.LuminositySolar=oraclePtr(-1)},
		"zero orbit": func(in *Input){in.OrbitAU=oraclePtr(0)},
		"negative orbit": func(in *Input){in.OrbitAU=oraclePtr(-1)},
		"nan temperature": func(in *Input){in.TemperatureK=oraclePtr(math.NaN())},
		"positive infinite luminosity": func(in *Input){in.LuminositySolar=oraclePtr(math.Inf(1))},
		"negative infinite orbit": func(in *Input){in.OrbitAU=oraclePtr(math.Inf(-1))},
	}{
		t.Run(name,func(t *testing.T){
			in:=oracleInput(5780,1,1)
			modify(&in)
			if _,err:=Evaluate(in); err==nil {t.Fatalf("invalid input accepted: %+v",in)}
		})
	}
}
