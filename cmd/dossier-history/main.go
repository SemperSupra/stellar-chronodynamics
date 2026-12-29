// Fixed public synthetic demonstration, separate from private canon.
package main
import(
 "encoding/json"
 "fmt"
 "os"
 "github.com/SemperSupra/stellar-chronodynamics/integrated"
 "github.com/SemperSupra/stellar-chronodynamics/e4stock"
 "github.com/SemperSupra/stellar-chronodynamics/e5resource"
 "github.com/SemperSupra/stellar-chronodynamics/e5society"
)
type Day struct{
 Day int `json:"day"`
 Resources e5resource.Result `json:"resources"`
 Society e5society.Result `json:"society"`
}
type History struct {
 ID string `json:"id"`
 EvidenceClass string `json:"evidence_class"`
 Opening e5resource.Opening `json:"opening"`
 Days []Day `json:"days"`
 Limitations []string `json:"limitations"`
}
func simulate(s integrated.Scenario, disrupted bool)(History,error){
 o,err:=e5resource.Handoff(s,20);if err!=nil{return History{},err}
 id:="steady";if disrupted{id="disrupted"}
 h:=History{ID:id,EvidenceClass:"SYNTHETIC",Opening:o,Days:[]Day{},Limitations:[]string{"All quantities and policy are fictional. Population-dependent demand covers local colony residents only; refuge, fragment and transit life support are outside this stock ledger.","Travel and repair costs are prescribed toy resources; generation dates and demographic changes are scripted, not predicted.","Contrasts vary several inputs and do not estimate causal effects."}}
 st:=e5society.State{Day:o.FirstDay-1,Colony:o.Population,ColonyWorkers:o.Population/2}
 stock:=o.Stock
 for offset:=0;offset<5;offset++{
  day:=o.FirstDay+offset
  a:=e5society.Action{Day:day,RefugeCapacity:4}
  ri:=e5resource.Input{Stock:stock,Population:st.Colony,Workers:st.ColonyWorkers,PerPerson:e4stock.Stock{Food:1,Water:1,Energy:1,Oxygen:1}}
  if st.Transit>0&&st.TransitArrival==day&&st.TransitTo=="COLONY"{ri.Population+=st.Transit;ri.Workers+=st.TransitWorkers}
  if offset==0{ri.Delivery=e4stock.Stock{Food:30,Water:30,Energy:30,Oxygen:30,Material:30}}
  recipe:=e4stock.Recipe{ID:"fictional-greenhouse",Input:e4stock.Stock{Water:1,Energy:1},Output:e4stock.Stock{Food:2},MaxRuns:2}
  ri.Recipe=&recipe
  if disrupted {
   switch offset{
   case 0:a.DamageShock=60;a.RepairRequested=20;ri.RepairCost=e4stock.Stock{Energy:2,Material:2}
   case 1:a.TransferRequested=2;a.TransferWorkers=1;a.TransferTo="REFUGE";a.TravelDays=2;ri.TravelCost=e4stock.Stock{Food:2,Energy:2}
   case 3:a.RepairRequested=40;ri.RepairCost=e4stock.Stock{Energy:2,Material:2}
   case 4:a.AdvanceGeneration=true;a.Births=1;a.FragmentRequested=1
   }
  }
  r,err:=e5resource.Step(ri);if err!=nil{return History{},fmt.Errorf("resource day %d: %w",day,err)}
  a.RepairPaid=r.RepairPaid;a.TravelPaid=r.TravelPaid
  q,err:=e5society.Step(st,a);if err!=nil{return History{},fmt.Errorf("society day %d: %w",day,err)}
  h.Days=append(h.Days,Day{day,r,q});stock=r.Closing;st=q.State
 }
 return h,nil
}
func main(){
 if len(os.Args)!=2{fmt.Fprintln(os.Stderr,"usage: dossier-history FOUNDING_JSON");os.Exit(2)}
 raw,err:=os.ReadFile(os.Args[1]);if err!=nil{panic(err)}
 var s integrated.Scenario;if err=json.Unmarshal(raw,&s);err!=nil{panic(err)}
 a,err:=simulate(s,false);if err!=nil{panic(err)}
 b,err:=simulate(s,true);if err!=nil{panic(err)}
 e:=json.NewEncoder(os.Stdout);e.SetIndent("","  ");if err=e.Encode([]History{a,b});err!=nil{panic(err)}
}
