package main
import "testing"
func fp(v float64)*float64{return &v}
func sp(v string)*string{return &v}
func scenario() Scenario{return Scenario{Version:"0.1",Grade:"SYNTHETIC_HYPOTHESES",Profiles:[]Profile{{ID:"surface",Class:"surface",Temp:Range{273,330},Pressure:Range{.5,5},Solvent:"water",Energy:[]string{"stellar"},Confidence:"hypothetical"}},Envs:[]Env{{ID:"test",Epoch:1,Temp:fp(295),Pressure:fp(1),Solvent:sp("water"),Energy:sp("stellar"),Grade:"SYNTHETIC"}}}}
func TestCompatible(t *testing.T){r,e:=run(scenario());if e!=nil||len(r)!=1||r[0].Decision!="COMPATIBLE_UNDER_ASSUMPTIONS"{t.Fatalf("bad screen: %+v %v",r,e)}}
func TestUnknown(t *testing.T){s:=scenario();s.Envs[0].Temp=nil;r,_:=run(s);if r[0].Decision!="INDETERMINATE"{t.Fatalf("unknown misclassified: %+v",r)}}
func TestConflictOverridesUnknown(t *testing.T){s:=scenario();s.Envs[0].Temp=nil;s.Envs[0].Solvent=sp("methane");r,_:=run(s);if r[0].Decision!="INCOMPATIBLE_UNDER_ASSUMPTIONS"{t.Fatalf("conflict misclassified: %+v",r)}}
func TestRejectFalseObservation(t *testing.T){s:=scenario();s.Grade="OBSERVED";if validate(s)==nil{t.Fatal("synthetic model treated as observed")}}
func TestRejectBadProfile(t *testing.T){s:=scenario();s.Profiles[0].Temp=Range{330,273};if validate(s)==nil{t.Fatal("invalid constraint admitted")}}
