// Package b4track measures exact membership in a bounded piecewise-linear
// interpolant of B1 model radii; this is not physical validation or prediction.
package b4track

import (
 "fmt"
 "math"
 "github.com/SemperSupra/stellar-chronodynamics/b3track"
 "github.com/SemperSupra/stellar-chronodynamics/hz"
)

const EvidenceClass = "UNVERIFIED_MODEL_LINEAR_RADIUS_INTERPOLATION"
type Window struct {
 LeftRow int `json:"left_row"`
 RightRow int `json:"right_row"`
 EnterYear float64 `json:"enter_year"`
 ExitYear float64 `json:"exit_year"`
}
type Result struct {
 EvidenceClass string `json:"evidence_class"`
 Source string `json:"source_unverified_label"`
 OrbitAU float64 `json:"orbit_au"`
 MaxGapLogYears float64 `json:"max_gap_log_years"`
 Rows int `json:"rows"`
 EligibleIntervals int `json:"eligible_intervals"`
 UnknownMSIntervals int `json:"unknown_ms_intervals"`
 ExcludedPhaseIntervals int `json:"excluded_phase_intervals"`
 EligibleYears float64 `json:"eligible_years"`
 UnknownMSYears float64 `json:"unknown_ms_years"`
 ExcludedPhaseYears float64 `json:"excluded_phase_years"`
 InterpolatedDwellYears float64 `json:"interpolated_dwell_years"`
 LongestInterpolatedDwellYears float64 `json:"longest_interpolated_dwell_years"`
 Windows []Window `json:"windows"`
 Limitation string `json:"limitation"`
}
func finite(v float64)bool{return !math.IsNaN(v)&&!math.IsInf(v,0)}
func valid(x,lo,hi float64)bool{return finite(x)&&x>=lo&&x<=hi}

// clip returns the portion of the normalized age interval satisfying
// interpolated radius <= orbit for inner edge, >= orbit for outer edge.
// If the two endpoints have different membership, there is exactly one
// crossing for this affine interpolant. Constant and tangential constraints
// need no approximate root search.
func clip(a,b,orbit float64,inner bool)(float64,float64,bool){
 ok:=func(x float64)bool{if inner{return x<=orbit};return x>=orbit}
 x,y:=ok(a),ok(b)
 if x&&y{return 0,1,true}
 if !x&&!y{return 0,0,false}
 u:=(orbit-a)/(b-a)
 u=math.Max(0,math.Min(1,u))
 if x{return 0,u,true}
 return u,1,true
}

// Solve computes B1 radii at actual eligible phase-0 samples then uses a
// piecewise-affine *radius* interpolation in linear time. It does NOT use B2's
// different stellar-property/log-age interpolation convention. Unknown phase,
// out-of-domain endpoints, and excessive log-age gaps cannot be bridged.
func Solve(rows []b3track.Row, orbit,maxGap float64,source string)(Result,error){
 if len(rows)<2||len(rows)>b3track.MaxRows||!finite(orbit)||orbit<=0||!valid(maxGap,math.SmallestNonzeroFloat64,15)||len(source)==0||len(source)>1024{return Result{},fmt.Errorf("invalid bounded interpolation inputs")}
 out:=Result{EvidenceClass:EvidenceClass,Source:source,OrbitAU:orbit,MaxGapLogYears:maxGap,Rows:len(rows),Windows:[]Window{},Limitation:"Exact membership only within assumed linear-radius interpolant between eligible model samples. Not continuous physical HZ membership, stellar model validation, actual star history, planetary habitability or admitted CHZ science."}
 bounds:=make([]hz.Result,len(rows))
 for i,r:=range rows{
  if !valid(r.AgeYears,1,1e15)||i>0&&r.AgeYears<=rows[i-1].AgeYears||!valid(r.LogT,0,6)||!valid(r.LogL,-20,20)||r.Phase < -1||r.Phase>100{return Result{},fmt.Errorf("invalid or unordered row %d",i)}
  t,l:=math.Pow(10,r.LogT),math.Pow(10,r.LogL)
  h,e:=hz.Evaluate(hz.Input{ID:"B4-endpoint",TemperatureK:&t,LuminositySolar:&l,OrbitAU:&orbit,SingleMainSequence:r.Phase==0})
  if e!=nil{return Result{},e};bounds[i]=h
 }
 // Accumulate connected intervals in elapsed years rather than subtracting
 // interpolated large absolute ages (which may round very short intervals).
 run:=0.0
 prevTouchesRight:=false
 for i:=1;i<len(rows);i++{
  a,b:=rows[i-1],rows[i];ha,hb:=bounds[i-1],bounds[i]
  dt:=b.AgeYears-a.AgeYears
  reset:=func(){run=0;prevTouchesRight=false}
  if a.Phase!=0||b.Phase!=0{out.ExcludedPhaseIntervals++;out.ExcludedPhaseYears+=dt;reset();continue}
  if math.Log10(b.AgeYears/a.AgeYears)>maxGap||ha.InnerAU==nil||ha.OuterAU==nil||hb.InnerAU==nil||hb.OuterAU==nil{out.UnknownMSIntervals++;out.UnknownMSYears+=dt;reset();continue}
  out.EligibleIntervals++;out.EligibleYears+=dt
  l1,r1,p:=clip(*ha.InnerAU,*hb.InnerAU,orbit,true)
  l2,r2,q:=clip(*ha.OuterAU,*hb.OuterAU,orbit,false)
  lo,hi:=math.Max(l1,l2),math.Min(r1,r2)
  if !p||!q||lo>hi{reset();continue}
  dur:=(hi-lo)*dt
  out.InterpolatedDwellYears+=dur
  if !prevTouchesRight||lo!=0{run=0}
  run+=dur
  out.LongestInterpolatedDwellYears=math.Max(out.LongestInterpolatedDwellYears,run)
  prevTouchesRight=hi==1
  enter,exit:=a.AgeYears+lo*dt,a.AgeYears+hi*dt
  if lo==0{enter=a.AgeYears};if hi==1{exit=b.AgeYears}
  out.Windows=append(out.Windows,Window{i-1,i,enter,exit})
 }
 return out,nil
}
