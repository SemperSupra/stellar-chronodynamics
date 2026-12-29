// Package b3track computes sampled main-sequence HZ overlap from phase-labelled MIST tables.
// It does not claim continuous-time habitability or scientific admission.
package b3track

import (
 "bufio"
 "fmt"
 "io"
 "math"
 "strconv"
 "strings"
 "github.com/SemperSupra/stellar-chronodynamics/stellartrack"
)
const MaxRows=4096
const EvidenceClass="UNVERIFIED_MODEL_TRACK_SAMPLED_REFERENCE"
type Row struct {
 AgeYears float64
 LogT float64
 LogL float64
 Phase int
}
type Result struct {
 EvidenceClass string `json:"evidence_class"`
 Source string `json:"source_unverified_label"`
 OrbitAU float64 `json:"orbit_au"`
 Rows int `json:"rows"`
 PhaseCounts map[int]int `json:"phase_counts"`
 MainSequenceRows int `json:"main_sequence_rows"`
 EligibleRows int `json:"eligible_rows"`
 UnknownMainSequenceRows int `json:"unknown_main_sequence_rows"`
 InsideRows int `json:"inside_rows"`
 FirstMSYear *float64 `json:"first_ms_year"`
 LastMSYear *float64 `json:"last_ms_year"`
 SampleIntersectionInnerAU *float64 `json:"sample_intersection_inner_au"`
 SampleIntersectionOuterAU *float64 `json:"sample_intersection_outer_au"`
 SampleIntersectionStatus string `json:"sample_intersection_status"`
 BothEndpointsInsideYears float64 `json:"both_endpoints_inside_years"`
 LongestBothEndpointsInsideYears float64 `json:"longest_both_endpoints_inside_years"`
 Limitation string `json:"limitation"`
}
func finite(v float64)bool{return !math.IsNaN(v)&&!math.IsInf(v,0)}
func Parse(r io.Reader)([]Row,error){
 s:=bufio.NewScanner(r);s.Buffer(make([]byte,4096),32768)
 cols:=0; age,logT,logL,phase:=-1,-1,-1,-1
 rows:=make([]Row,0)
 for s.Scan(){
  line:=strings.TrimSpace(s.Text())
  if line==""{continue}
  if strings.HasPrefix(line,"#"){
   f:=strings.Fields(strings.TrimPrefix(line,"#"))
   if len(f)>0&&f[0]=="star_age"{
    if cols!=0||len(rows)>0{return nil,fmt.Errorf("duplicate column header")}
    cols=len(f)
    for i,k:=range f{switch k{case "star_age":age=i;case "log_Teff":logT=i;case "log_L":logL=i;case "phase":phase=i}}
    if age<0||logT<0||logL<0||phase<0{return nil,fmt.Errorf("missing required columns")}
   }
   continue
  }
  if cols==0{return nil,fmt.Errorf("missing named header")}
  f:=strings.Fields(line);if len(f)!=cols{return nil,fmt.Errorf("row column mismatch")}
  var v [4]float64
  for i,c:=range []int{age,logT,logL,phase}{n,e:=strconv.ParseFloat(f[c],64);if e!=nil||!finite(n){return nil,fmt.Errorf("invalid row value")};v[i]=n}
  if v[0]<1||v[0]>1e15||v[1]<0||v[1]>6||v[2] < -20||v[2]>20||v[3]!=math.Trunc(v[3])||v[3] < -1||v[3]>100 {return nil,fmt.Errorf("out of domain row")}
  if len(rows)>0&&v[0]<=rows[len(rows)-1].AgeYears{return nil,fmt.Errorf("nonincreasing age")}
  rows=append(rows,Row{v[0],v[1],v[2],int(v[3])})
  if len(rows)>MaxRows{return nil,fmt.Errorf("too many rows")}
 }
 if e:=s.Err();e!=nil{return nil,e}
 if len(rows)<2{return nil,fmt.Errorf("too few rows")}
 return rows,nil
}
func Analyze(rows []Row, orbit float64, source string)(Result,error){
 if len(rows)<2||len(rows)>MaxRows||!finite(orbit)||orbit<=0||source==""{return Result{},fmt.Errorf("invalid analysis inputs")}
 in:=stellartrack.Input{ID:"B3-sampled",Source:source,MaxGapLogYears:1,OrbitAU:&orbit}
 for _,r:=range rows{
  x:=math.Log10(r.AgeYears);t:=math.Pow(10,r.LogT);l:=r.LogL
  p:=stellartrack.PhaseUnsupported;if r.Phase==0{p=stellartrack.PhaseAffirmed}
  in.Rows=append(in.Rows,stellartrack.Point{LogAgeYears:x,TemperatureK:&t,LogLuminositySolar:&l,Phase:p})
  in.QueryLogAgeYears=append(in.QueryLogAgeYears,x)
 }
 track,e:=stellartrack.Run(in);if e!=nil{return Result{},e}
 out:=Result{EvidenceClass:EvidenceClass,Source:source,OrbitAU:orbit,Rows:len(rows),PhaseCounts:map[int]int{},SampleIntersectionStatus:"UNKNOWN",Limitation:"MIST model samples and B1 static reference only. Endpoint-pair durations are sample statistics, not proven continuous HZ time, life, observation or scientific admission."}
 inner,outer:=0.0,math.Inf(1)
 prevInside:=false;run:=0.0
 for i,r:=range rows{
  out.PhaseCounts[r.Phase]++
  h:=track.Samples[i].HZ
  inside:=false
  if r.Phase==0{
   out.MainSequenceRows++
   if out.FirstMSYear==nil{v:=r.AgeYears;out.FirstMSYear=&v}
   v:=r.AgeYears;out.LastMSYear=&v
   if h.InnerAU==nil||h.OuterAU==nil{
    out.UnknownMainSequenceRows++
   }else{
    out.EligibleRows++;inner=math.Max(inner,*h.InnerAU);outer=math.Min(outer,*h.OuterAU)
    inside=orbit>=*h.InnerAU&&orbit<=*h.OuterAU
    if inside{out.InsideRows++}
   }
  }
  if i>0&&inside&&prevInside{dt:=r.AgeYears-rows[i-1].AgeYears;out.BothEndpointsInsideYears+=dt;run+=dt;out.LongestBothEndpointsInsideYears=math.Max(out.LongestBothEndpointsInsideYears,run)}else{run=0}
  prevInside=inside
 }
 if out.EligibleRows>0&&out.UnknownMainSequenceRows==0{
  out.SampleIntersectionInnerAU=&inner;out.SampleIntersectionOuterAU=&outer
  if inner<=outer{out.SampleIntersectionStatus="NONEMPTY_SAMPLED_INTERSECTION"}else{out.SampleIntersectionStatus="EMPTY_SAMPLED_INTERSECTION"}
 }
 return out,nil
}
