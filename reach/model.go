// Package reach computes present catalog-position separations and fictional
// constant-speed travel times; not orbital integration or mission feasibility.
package reach
import("fmt";"math")
const LightYearsPerParsec=3.261563777
type Position struct{
 Host string `json:"host"`
 RA *float64 `json:"ra_deg"`
 Dec *float64 `json:"dec_deg"`
 Distance *float64 `json:"distance_pc"`
 ErrPlus *float64 `json:"distance_err_plus_pc"`
 ErrMinus *float64 `json:"distance_err_minus_pc"`
}
type Input struct{Positions []Position `json:"positions"`; SpeedFractionC float64 `json:"speed_fraction_c"`}
type Pair struct{
 A string `json:"a"`; B string `json:"b"`; Status string `json:"status"`
 DistancePC *float64 `json:"distance_pc"`; DistanceLY *float64 `json:"distance_ly"`
 RadialLowerLY *float64 `json:"radial_lower_ly"`; RadialUpperLY *float64 `json:"radial_upper_ly"`
 ScenarioYears *float64 `json:"scenario_years"`
}
type Result struct{EvidenceClass string `json:"evidence_class"`; SpeedFractionC float64 `json:"speed_fraction_c"`; Pairs []Pair `json:"pairs"`; Limitations []string `json:"limitations"`}
func finite(n float64)bool{return !math.IsNaN(n)&&!math.IsInf(n,0)}
func rangeP(p *float64,lo,hi float64)bool{return p==nil||(finite(*p)&&*p>=lo&&*p<=hi)}
func ptr(x float64)*float64{return &x}
func Run(in Input)(Result,error){
 if len(in.Positions)<2||len(in.Positions)>64||!finite(in.SpeedFractionC)||in.SpeedFractionC<1e-6||in.SpeedFractionC>=1{return Result{},fmt.Errorf("invalid position count/speed")}
 ids:=map[string]bool{}
 for _,p:=range in.Positions{
  if p.Host==""||len(p.Host)>256||ids[p.Host]||!rangeP(p.RA,0,360)||!rangeP(p.Dec,-90,90)||!rangeP(p.Distance,1e-6,1e7)||!rangeP(p.ErrPlus,0,1e7)||!rangeP(p.ErrMinus,-1e7,0){return Result{},fmt.Errorf("invalid or duplicate position")}
  if p.Distance!=nil&&p.ErrMinus!=nil&&*p.Distance+*p.ErrMinus<0{return Result{},fmt.Errorf("negative radial lower bound")}
  ids[p.Host]=true
 }
 r:=Result{EvidenceClass:"UNVERIFIED_INPUT_GEOMETRIC_REFERENCE",SpeedFractionC:in.SpeedFractionC,Pairs:[]Pair{},Limitations:[]string{"Positions are present catalog coordinates, no proper motion, radial velocity or Galactic dynamics.","Distance interval is a conservative radial-error envelope conditional on fixed angles, not a confidence interval; angular errors ignored.","Travel years assume fictional constant speed, no acceleration, time dilation, propulsion, shielding, energy, or feasibility."}}
 vec:=func(p Position)[3]float64{a,b:=*p.RA*math.Pi/180,*p.Dec*math.Pi/180;d:=*p.Distance;return [3]float64{d*math.Cos(b)*math.Cos(a),d*math.Cos(b)*math.Sin(a),d*math.Sin(b)}}
 for i,a:=range in.Positions{for _,b:=range in.Positions[i+1:]{
  q:=Pair{A:a.Host,B:b.Host,Status:"UNKNOWN"}
  if a.RA!=nil&&a.Dec!=nil&&a.Distance!=nil&&b.RA!=nil&&b.Dec!=nil&&b.Distance!=nil{
   x,y:=vec(a),vec(b);d:=math.Hypot(math.Hypot(x[0]-y[0],x[1]-y[1]),x[2]-y[2]);l:=d*LightYearsPerParsec
   q.DistancePC=ptr(d);q.DistanceLY=ptr(l);q.ScenarioYears=ptr(l/in.SpeedFractionC);q.Status="GEOMETRIC_REFERENCE"
   if a.ErrPlus!=nil&&a.ErrMinus!=nil&&b.ErrPlus!=nil&&b.ErrMinus!=nil{
    e:=math.Max(*a.ErrPlus,-*a.ErrMinus)+math.Max(*b.ErrPlus,-*b.ErrMinus)
    q.RadialLowerLY=ptr(math.Max(0,d-e)*LightYearsPerParsec);q.RadialUpperLY=ptr((d+e)*LightYearsPerParsec)
   }
  }
  r.Pairs=append(r.Pairs,q)
 }}
 return r,nil
}
