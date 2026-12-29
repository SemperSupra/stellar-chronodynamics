// Package e5resource provides an explicit E3-to-E5 custody bridge and a
// bounded synthetic, population-coupled day step over the existing E4 ledger.
package e5resource

import (
 "fmt"
 "github.com/SemperSupra/stellar-chronodynamics/e4stock"
 "github.com/SemperSupra/stellar-chronodynamics/integrated"
 "github.com/SemperSupra/stellar-chronodynamics/settlement"
)

const MaxPopulation int64 = 1000000

type Opening struct {
 Stock e4stock.Stock `json:"stock"`
 Population int64 `json:"population"`
 FirstDay int `json:"first_day"`
 Founding integrated.Result `json:"founding"`
 ExternalOxygen int64 `json:"external_oxygen"`
}

// Handoff retains the E3 witness and introduces oxygen as a separately
// declared fictional supply. No E3 labor-hour inventory is converted to
// a physical stock or counted as a person. FirstDay is the next absolute
// zero-based day; no founding-day demand is replayed.
func Handoff(s integrated.Scenario, oxygen int64) (Opening,error) {
 if oxygen<0 || oxygen>e4stock.MaxQuantity{return Opening{},fmt.Errorf("oxygen outside bounds")}
 f,err:=integrated.Simulate(s);if err!=nil{return Opening{},err}
 if f.Stage!="COMMISSIONED" || f.Transit!=(settlement.Stock{}) || f.TransitPeople!=0 || f.ColonyPeople<=0{return Opening{},fmt.Errorf("handoff requires commissioned colony and empty transit custody")}
 stock:=e4stock.Stock{Food:int64(f.Colony.Food),Water:int64(f.Colony.Water),Energy:int64(f.Colony.Energy),Material:int64(f.Colony.Material),Oxygen:oxygen}
 if !valid(stock){return Opening{},fmt.Errorf("colony stock outside day-step bounds")}
 return Opening{Stock:stock,Population:int64(f.ColonyPeople),FirstDay:s.Days,Founding:f,ExternalOxygen:oxygen},nil
}

type Input struct {
 Stock e4stock.Stock `json:"stock"`
 Population int64 `json:"population"`
 PerPerson e4stock.Stock `json:"per_person"`
 Delivery e4stock.Stock `json:"delivery"`
 RepairCost e4stock.Stock `json:"repair_cost"`
 TravelCost e4stock.Stock `json:"travel_cost"`
 Recipe *e4stock.Recipe `json:"recipe"`
 Workers int64 `json:"workers"`
}

type Result struct {
 Closing e4stock.Stock `json:"closing"`
 Unmet e4stock.Stock `json:"unmet"`
 RepairPaid bool `json:"repair_paid"`
 TravelPaid bool `json:"travel_paid"`
 Ledger e4stock.Day `json:"ledger"`
 RepairSpent e4stock.Stock `json:"repair_spent"`
 TravelSpent e4stock.Stock `json:"travel_spent"`
}

func vector(s e4stock.Stock)[5]int64{return [5]int64{s.Food,s.Water,s.Energy,s.Oxygen,s.Material}}
func stock(v [5]int64)e4stock.Stock{return e4stock.Stock{Food:v[0],Water:v[1],Energy:v[2],Oxygen:v[3],Material:v[4]}}
func valid(s e4stock.Stock)bool{
 for _,v:=range vector(s){if v<0||v>e4stock.MaxQuantity{return false}}
 return true
}
func debit(s,c e4stock.Stock)(e4stock.Stock,bool) {
 if c==(e4stock.Stock{}){return s,false}
 a,b:=vector(s),vector(c)
 for i,v:=range b{if v>a[i]{return s,false}}
 for i,v:=range b{a[i]-=v}
 return stock(a),true
}

// Step computes opening residents' demand and labor-limited production via
// the E4 one-day ledger, then charges repair before travel. Failed costs are
// atomic and a zero cost is NOT a paid action. Technology gating is not
// bypassed: this adapter only accepts prerequisite-free recipes, and no
// implicit technology schedule is invented. Workers are a count of persons;
// the fictional rule is at most one recipe run per available worker/day.
func Step(in Input)(Result,error){
 if in.Population<0||in.Population>MaxPopulation||in.Workers<0||in.Workers>in.Population{return Result{},fmt.Errorf("invalid population or worker count")}
 for _,s:=range []e4stock.Stock{in.Stock,in.PerPerson,in.Delivery,in.RepairCost,in.TravelCost}{if !valid(s){return Result{},fmt.Errorf("resource input outside bounds")}}
 d:=vector(in.PerPerson)
 for i,v:=range d{if in.Population>0&&v>e4stock.MaxQuantity/in.Population{return Result{},fmt.Errorf("population-coupled demand exceeds bounds")};d[i]*=in.Population}
 q:=e4stock.Input{Days:1,Initial:in.Stock,Demand:stock(d),Deliveries:[]e4stock.Delivery{{Day:1,Quantity:in.Delivery}}}
 if in.Recipe!=nil{
  recipe:=*in.Recipe
  if len(recipe.Requires)>0{return Result{},fmt.Errorf("technology prerequisites require separately admitted adapter")}
  // When no run can execute, still validate the full recipe without
  // committing any state. Use the existing pure E4 validator by running a
  // bounded zero-stock one-day probe; no outputs of this probe escape.
  if in.Workers==0 {
   if _,err:=e4stock.Run(e4stock.Input{Days:1,Recipes:[]e4stock.Recipe{recipe}});err!=nil{return Result{},err}
  }else{
   if recipe.MaxRuns<1||recipe.MaxRuns>e4stock.MaxRuns{return Result{},fmt.Errorf("invalid recipe capacity")}
   if recipe.MaxRuns>in.Workers{recipe.MaxRuns=in.Workers}
   q.Recipes=[]e4stock.Recipe{recipe}
  }
 }
 r,err:=e4stock.Run(q);if err!=nil{return Result{},err}
 ledger:=r.Days[0]
 close,repair:=debit(ledger.Stock,in.RepairCost)
 close,travel:=debit(close,in.TravelCost)
 if !valid(close){return Result{},fmt.Errorf("closing stock outside next-step bounds")}
 out:=Result{Closing:close,Unmet:ledger.Unmet,RepairPaid:repair,TravelPaid:travel,Ledger:ledger}
 if repair{out.RepairSpent=in.RepairCost}
 if travel{out.TravelSpent=in.TravelCost}
 a,b,c,z:=vector(ledger.Stock),vector(out.RepairSpent),vector(out.TravelSpent),vector(close)
 for i:=range a{if a[i]!=b[i]+c[i]+z[i]{return Result{},fmt.Errorf("intervention ledger invariant")}}
 return out,nil
}
