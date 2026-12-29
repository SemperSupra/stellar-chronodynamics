// Hypothetical ecological constraint screening; never infers life.
package main
import (
 "encoding/json"
 "errors"
 "flag"
 "fmt"
 "math"
 "os"
 "path/filepath"
 "sort"
)
type Range struct { Min float64 `json:"min"`; Max float64 `json:"max"` }
type Profile struct { ID string `json:"id"`; Class string `json:"habitat_class"`; Temp Range `json:"temperature_k"`; Pressure Range `json:"pressure_bar"`; Solvent string `json:"solvent"`; Energy []string `json:"energy_sources"`; Confidence string `json:"confidence"` }
type Env struct { ID string `json:"id"`; Epoch float64 `json:"epoch_gyr"`; Temp *float64 `json:"temperature_k"`; Pressure *float64 `json:"pressure_bar"`; Solvent *string `json:"available_solvent"`; Energy *string `json:"energy_source"`; Grade string `json:"evidence"` }
type Scenario struct { Version string `json:"schema_version"`; Grade string `json:"evidence_grade"`; Profiles []Profile `json:"profiles"`; Envs []Env `json:"environments"` }
type Result struct { Profile string `json:"profile"`; Environment string `json:"environment"`; Epoch float64 `json:"epoch_gyr"`; Decision string `json:"decision"`; Reasons []string `json:"reasons"`; Grade string `json:"evidence_grade"` }
func finite(v float64)bool{return !math.IsNaN(v)&&!math.IsInf(v,0)}
func validate(s Scenario)error{
 if s.Version!="0.1"||s.Grade!="SYNTHETIC_HYPOTHESES" {return errors.New("only versioned synthetic hypotheses are admitted")}
 if len(s.Profiles)<1||len(s.Profiles)>64||len(s.Envs)<1||len(s.Envs)>500{return errors.New("invalid number of profiles or environments")}
 seen:=map[string]bool{}
 for _,p:=range s.Profiles {
  if p.ID==""||seen[p.ID]||p.Class==""||p.Solvent==""||len(p.Energy)==0||p.Confidence!="hypothetical"{return fmt.Errorf("invalid profile %q",p.ID)}
  seen[p.ID]=true
  if !finite(p.Temp.Min)||!finite(p.Temp.Max)||p.Temp.Min<=0||p.Temp.Max<=p.Temp.Min{return fmt.Errorf("invalid temperature %q",p.ID)}
  if !finite(p.Pressure.Min)||!finite(p.Pressure.Max)||p.Pressure.Min<0||p.Pressure.Max<=p.Pressure.Min{return fmt.Errorf("invalid pressure %q",p.ID)}
 }
 ids:=map[string]bool{}
 for _,e:=range s.Envs{
  if e.ID==""||!finite(e.Epoch)||e.Epoch<0||e.Grade!="SYNTHETIC" {return fmt.Errorf("invalid environment %q",e.ID)}
  key:=fmt.Sprintf("%s|%.9f",e.ID,e.Epoch);if ids[key]{return fmt.Errorf("duplicate environment %s",key)};ids[key]=true
  if e.Temp!=nil&&(!finite(*e.Temp)||*e.Temp<=0){return fmt.Errorf("invalid env temperature %q",e.ID)}
  if e.Pressure!=nil&&(!finite(*e.Pressure)||*e.Pressure<0){return fmt.Errorf("invalid env pressure %q",e.ID)}
 }
 return nil
}
func evaluate(p Profile,e Env)Result{
 r:=Result{Profile:p.ID,Environment:e.ID,Epoch:e.Epoch,Decision:"COMPATIBLE_UNDER_ASSUMPTIONS",Reasons:[]string{},Grade:"SPECULATIVE_CONSTRAINT_SCREEN"}
 failed,unknown:=false,false
 if e.Temp==nil {unknown=true;r.Reasons=append(r.Reasons,"unknown temperature")}else if *e.Temp<p.Temp.Min||*e.Temp>p.Temp.Max{failed=true;r.Reasons=append(r.Reasons,"temperature mismatch")}
 if e.Pressure==nil {unknown=true;r.Reasons=append(r.Reasons,"unknown pressure")}else if *e.Pressure<p.Pressure.Min||*e.Pressure>p.Pressure.Max{failed=true;r.Reasons=append(r.Reasons,"pressure mismatch")}
 if e.Solvent==nil {unknown=true;r.Reasons=append(r.Reasons,"unknown solvent")}else if *e.Solvent!=p.Solvent{failed=true;r.Reasons=append(r.Reasons,"solvent mismatch")}
 if e.Energy==nil {unknown=true;r.Reasons=append(r.Reasons,"unknown energy")}else{match:=false;for _,v:=range p.Energy{if v==*e.Energy{match=true}};if !match{failed=true;r.Reasons=append(r.Reasons,"energy mismatch")}}
 if failed{r.Decision="INCOMPATIBLE_UNDER_ASSUMPTIONS"}else if unknown{r.Decision="INDETERMINATE"}
 if len(r.Reasons)==0{r.Reasons=append(r.Reasons,"declared synthetic constraints satisfied; not evidence of life")}
 return r
}
func run(s Scenario)([]Result,error){
 if e:=validate(s);e!=nil{return nil,e}
 out:=[]Result{}
 for _,p:=range s.Profiles{for _,e:=range s.Envs{out=append(out,evaluate(p,e))}}
 sort.Slice(out,func(i,j int)bool{a,b:=out[i],out[j];if a.Profile!=b.Profile{return a.Profile<b.Profile};if a.Environment!=b.Environment{return a.Environment<b.Environment};return a.Epoch<b.Epoch})
 return out,nil
}
func main(){
 input:=flag.String("input","fixtures/habitat_eras.json","synthetic fixture")
 out:=flag.String("out",".local/habitat","output")
 flag.Parse()
 raw,e:=os.ReadFile(*input);if e!=nil{fatal(e)}
 var s Scenario;if e=json.Unmarshal(raw,&s);e!=nil{fatal(e)}
 results,e:=run(s);if e!=nil{fatal(e)}
 if e=os.MkdirAll(*out,0755);e!=nil{fatal(e)}
 b,e:=json.MarshalIndent(results,"","  ");if e!=nil{fatal(e)}
 if e=os.WriteFile(filepath.Join(*out,"findings.json"),append(b,'\n'),0644);e!=nil{fatal(e)}
 counts:=map[string]int{};for _,r:=range results{counts[r.Decision]++}
 fmt.Printf("SYNTHETIC profiles=%d environments=%d compatible=%d incompatible=%d indeterminate=%d\n",len(s.Profiles),len(s.Envs),counts["COMPATIBLE_UNDER_ASSUMPTIONS"],counts["INCOMPATIBLE_UNDER_ASSUMPTIONS"],counts["INDETERMINATE"])
}
func fatal(e error){fmt.Fprintln(os.Stderr,e);os.Exit(1)}
