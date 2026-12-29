package stellartrack

import (
	"encoding/json"
	"math"
	"os"
	"reflect"
	"testing"
)

func number(v float64)*float64{return &v}
func closeTo(t *testing.T, got *float64,want float64){
	t.Helper()
	if got==nil||math.Abs(*got-want)>1e-10*math.Max(1,math.Abs(want)){t.Fatalf("got %v want %g",got,want)}
}
func fixture(t *testing.T,name string)Input{
	t.Helper(); d,err:=os.ReadFile("../fixtures/"+name);if err!=nil{t.Fatal(err)}
	var in Input;if err:=json.Unmarshal(d,&in);err!=nil{t.Fatal(err)};return in
}
func validInput()Input{
	return Input{ID:"test",Source:"SYNTHETIC",Rows:[]Point{
		{8,number(5780),number(0),PhaseAffirmed},
		{9,number(5780),number(math.Log10(4)),PhaseAffirmed},
	},QueryLogAgeYears:[]float64{8,8.5,9},MaxGapLogYears:1.0,OrbitAU:number(1)}
}

func TestSyntheticFixtureReference(t *testing.T){
	in:=fixture(t,"stellartrack-synthetic.json")
	got,err:=Run(in);if err!=nil{t.Fatal(err)}
	if got.EvidenceClass!="UNVERIFIED_TRACK_INPUT_NUMERICAL_REFERENCE"||len(got.Samples)!=7{t.Fatalf("%+v",got)}
	statuses:=[]string{"UNKNOWN","TABULATED","INTERPOLATED","TABULATED","INTERPOLATED","TABULATED","UNKNOWN"}
	hzStatuses:=[]string{"UNKNOWN","OUTSIDE_OUTER_EDGE","WITHIN_REFERENCE","WITHIN_REFERENCE","INSIDE_INNER_EDGE","INSIDE_INNER_EDGE","UNKNOWN"}
	// Independent analytical values: 0.25, 0.5, 1, 2, 4 Lsun at
	// constant reference temperature, not derived from production code.
	luminosities:=[]float64{0,.25,.5,1,2,4,0}
	for idx,sample:=range got.Samples{
		if sample.Status!=statuses[idx]||sample.HZ.Status!=hzStatuses[idx]{t.Fatalf("index %d: %+v",idx,sample)}
		if idx==0||idx==6 {
			if sample.Left!=nil||sample.Right!=nil||sample.HZ.InnerAU!=nil{t.Fatalf("fabricated out-of-domain result %+v",sample)}
		}else{
			closeTo(t,sample.LuminositySolar,luminosities[idx])
			closeTo(t,sample.HZ.InnerAU,math.Sqrt(luminosities[idx]/1.107))
			closeTo(t,sample.HZ.OuterAU,math.Sqrt(luminosities[idx]/.356))
		}
	}
	replay,err:=Run(in);if err!=nil||!reflect.DeepEqual(replay,got){t.Fatal("not deterministic",err)}
}

func TestRealModelExcerptUnknownPhase(t *testing.T){
	in:=fixture(t,"stellartrack-bhac15-excerpt.json")
	result,err:=Run(in);if err!=nil{t.Fatal(err)}
	// Values independently read from source record first four rows and
	// midpoint arithmetic (two halves of source row brackets).
	temperatures:=[]float64{0,4397,4397,4397,4396.5,4396,4396,0}
	logLum:=[]float64{0,.508,.5055,.503,.498,.493,.488,0}
	for idx,sample:=range result.Samples {
		if sample.HZ.Status!="UNKNOWN"||sample.HZ.InnerAU!=nil||sample.Phase!=PhaseUnknown{t.Fatalf("phase fabrication: %+v",sample)}
		if idx==0||idx==7{
			if sample.Status!="UNKNOWN"||sample.TemperatureK!=nil{t.Fatal("extrapolation")}
		}else{
			closeTo(t,sample.TemperatureK,temperatures[idx])
			closeTo(t,sample.LogLuminositySolar,logLum[idx])
			closeTo(t,sample.LuminositySolar,math.Pow(10,logLum[idx]))
		}
	}
}

func TestGapMissingPhaseDomainControls(t *testing.T){
	for _,tc:=range []struct{
		name string
		mutate func(*Input)
		status,hzStatus string
	}{
		{"wide gap",func(i *Input){i.MaxGapLogYears=.9},"UNKNOWN","UNKNOWN"},
		{"missing temperature",func(i *Input){i.Rows[0].TemperatureK=nil},"UNKNOWN","UNKNOWN"},
		{"missing luminosity",func(i *Input){i.Rows[1].LogLuminositySolar=nil},"UNKNOWN","UNKNOWN"},
		{"phase change",func(i *Input){i.Rows[1].Phase=PhaseUnsupported},"INTERPOLATED","UNKNOWN"},
		{"both unsupported",func(i *Input){i.Rows[0].Phase=PhaseUnsupported;i.Rows[1].Phase=PhaseUnsupported},"INTERPOLATED","UNKNOWN"},
		{"phase unknown",func(i *Input){i.Rows[0].Phase=PhaseUnknown},"INTERPOLATED","UNKNOWN"},
		{"temperature outside B1",func(i *Input){i.Rows[0].TemperatureK=number(8000);i.Rows[1].TemperatureK=number(8000)},"INTERPOLATED","UNKNOWN"},
		{"missing orbit",func(i *Input){i.OrbitAU=nil},"INTERPOLATED","UNKNOWN"},
		{"gap inclusive",func(i *Input){},"INTERPOLATED","INSIDE_INNER_EDGE"},
	}{
		t.Run(tc.name,func(t *testing.T){
			in:=validInput();tc.mutate(&in)
			got,err:=Run(in);if err!=nil{t.Fatal(err)}
			s:=got.Samples[1];if s.Status!=tc.status||s.HZ.Status!=tc.hzStatus{t.Fatalf("%+v",s)}
			if tc.name=="missing orbit"&&s.HZ.InnerAU==nil{t.Fatal("reference radius should remain known")}
			if tc.name=="wide gap"&&(s.TemperatureK!=nil||s.LogLuminositySolar!=nil){t.Fatal("fabricated across gap")}
		})
	}
}
func TestInvalidInputs(t *testing.T){
	for _,tc:=range []struct{name string;mutate func(*Input)}{
		{"duplicates",func(i *Input){i.Rows[1].LogAgeYears=i.Rows[0].LogAgeYears}},
		{"reversed",func(i *Input){i.Rows[1].LogAgeYears=7}},
		{"nan age",func(i *Input){i.Rows[0].LogAgeYears=math.NaN()}},
		{"duplicate queries",func(i *Input){i.QueryLogAgeYears[1]=8}},
		{"reversed queries",func(i *Input){i.QueryLogAgeYears[1]=7}},
		{"infinite query",func(i *Input){i.QueryLogAgeYears[1]=math.Inf(1)}},
		{"zero gap",func(i *Input){i.MaxGapLogYears=0}},
		{"bad phase",func(i *Input){i.Rows[0].Phase=""}},
		{"bad temperature",func(i *Input){i.Rows[0].TemperatureK=number(0)}},
		{"bad luminosity",func(i *Input){i.Rows[0].LogLuminositySolar=number(21)}},
		{"bad orbit",func(i *Input){i.OrbitAU=number(-1)}},
		{"empty source",func(i *Input){i.Source=""}},
		{"no rows",func(i *Input){i.Rows=nil}},
		{"no queries",func(i *Input){i.QueryLogAgeYears=nil}},
	}{
		t.Run(tc.name,func(t *testing.T){in:=validInput();tc.mutate(&in);if _,err:=Run(in);err==nil{t.Fatal("accepted invalid input")}})
	}
}
