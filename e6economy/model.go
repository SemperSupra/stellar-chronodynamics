// Package e6economy composes the frozen E5 and E4 synthetic ledgers into a
// four-location economy with explicit, delayed cargo custody.
package e6economy

import (
 "fmt"
 "github.com/SemperSupra/stellar-chronodynamics/e4stock"
 "github.com/SemperSupra/stellar-chronodynamics/e5resource"
)

const MaxDays=365
const MaxShipments=128
const MaxTech=64
var locationIDs=[4]string{"colony","refuge","transit","fragment"}

type Location struct {
 ID string `json:"id"`
 Initial e4stock.Stock `json:"initial"`
 PerPerson e4stock.Stock `json:"per_person"`
 Maintenance e4stock.Stock `json:"maintenance"`
 Population []int64 `json:"population"`
 Workers []int64 `json:"workers"`
 Recipe *e4stock.Recipe `json:"recipe,omitempty"`
}
type Shipment struct{
 ID string `json:"id"`
 From string `json:"from"`
 To string `json:"to"`
 Depart int `json:"depart"`
 Arrive int `json:"arrive"`
 Quantity e4stock.Stock `json:"quantity"`
}
type Input struct{
 Days int `json:"days"`
 Locations []Location `json:"locations"`
 Tech []e4stock.Technology `json:"tech"`
 Shipments []Shipment `json:"shipments"`
}
type LocationDay struct{
 ID string `json:"id"`
 Population int64 `json:"population"`
 Workers int64 `json:"workers"`
 Status string `json:"recipe_status"`
 Resources e5resource.Result `json:"resources"`
 Dispatched e4stock.Stock `json:"dispatched"`
 Closing e4stock.Stock `json:"closing"`
}
type ShipmentEvent struct{
 ID string `json:"id"`
 Status string `json:"status"`
}
type Day struct{
 Day int `json:"day"`
 Locations []LocationDay `json:"locations"`
 Shipments []ShipmentEvent `json:"shipments"`
 CargoInFlight e4stock.Stock `json:"cargo_in_flight"`
 CombinedClosing e4stock.Stock `json:"combined_closing"`
 Produced e4stock.Stock `json:"produced"`
 Used e4stock.Stock `json:"used"`
}
type Result struct{
 EvidenceClass string `json:"evidence_class"`
 Days []Day `json:"days"`
 Limitation string `json:"limitation"`
}

func vec(s e4stock.Stock)[5]int64{return [5]int64{s.Food,s.Water,s.Energy,s.Oxygen,s.Material}}
func st(v [5]int64)e4stock.Stock{return e4stock.Stock{Food:v[0],Water:v[1],Energy:v[2],Oxygen:v[3],Material:v[4]}}
func add(a,b e4stock.Stock)e4stock.Stock{x,y:=vec(a),vec(b);for i:=range x{x[i]+=y[i]};return st(x)}
func sub(a,b e4stock.Stock)(e4stock.Stock,bool){x,y:=vec(a),vec(b);for i:=range x{if x[i]<y[i]{return a,false};x[i]-=y[i]};return st(x),true}
func valid(s e4stock.Stock)bool{for _,v:=range vec(s){if v<0||v>e4stock.MaxQuantity{return false}};return true}
func location(id string)int{for i,name:=range locationIDs{if name==id{return i}};return -1}
func validID(s string)bool{return len(s)>0&&len(s)<=64}
func validate(in Input)([4]*Location,map[string]int,error){
 var loc [4]*Location
 tech:=map[string]int{}
 if in.Days<1||in.Days>MaxDays||len(in.Locations)!=4||len(in.Tech)>MaxTech||len(in.Shipments)>MaxShipments{return loc,nil,fmt.Errorf("input bounds")}
 for _,t:=range in.Tech{
  if !validID(t.ID)||t.UnlockDay<1||t.UnlockDay>MaxDays||tech[t.ID]!=0{return loc,nil,fmt.Errorf("invalid technology")}
  tech[t.ID]=t.UnlockDay
 }
 for _,t:=range in.Tech{
  seen:=map[string]bool{}
  for _,p:=range t.Requires{if tech[p]==0||tech[p]>=t.UnlockDay||seen[p]{return loc,nil,fmt.Errorf("technology prerequisite not strictly earlier")};seen[p]=true}
 }
 for i:=range in.Locations{
  l:=&in.Locations[i];idx:=location(l.ID)
  if idx<0||loc[idx]!=nil||len(l.Population)!=in.Days||len(l.Workers)!=in.Days||!valid(l.Initial)||!valid(l.PerPerson)||!valid(l.Maintenance){return loc,nil,fmt.Errorf("invalid location")}
  loc[idx]=l
  for d,p:=range l.Population{if p<0||p>e5resource.MaxPopulation||l.Workers[d]<0||l.Workers[d]>p{return loc,nil,fmt.Errorf("invalid population or workers")};for _,n:=range vec(l.PerPerson){if p>0&&n>e4stock.MaxQuantity/p{return loc,nil,fmt.Errorf("demand bound")}}}
  if l.Recipe!=nil{
   r:=*l.Recipe
   if len(r.Requires)>MaxTech{return loc,nil,fmt.Errorf("too many recipe prerequisites")}
   seen:=map[string]bool{}
   for _,p:=range r.Requires{if tech[p]==0||seen[p]{return loc,nil,fmt.Errorf("unknown or repeated recipe prerequisite")};seen[p]=true}
   r.Requires=nil
   // Delegate recipe validation to the existing one-day E4/E5 kernel,
   // including when the actual recipe will never unlock within the horizon.
   if _,err:=e5resource.Step(e5resource.Input{Recipe:&r});err!=nil{return loc,nil,fmt.Errorf("recipe: %w",err)}
  }
 }
 seen:=map[string]bool{}
 for _,s:=range in.Shipments{
  if !validID(s.ID)||seen[s.ID]||location(s.From)<0||location(s.To)<0||s.From==s.To||s.Depart<1||s.Depart>in.Days||s.Arrive<=s.Depart||s.Arrive>MaxDays+MaxDays||!valid(s.Quantity)||s.Quantity==(e4stock.Stock{}){return loc,nil,fmt.Errorf("invalid shipment")}
  seen[s.ID]=true
 }
 return loc,tech,nil
}

// Run orders each day: arrivals, independent local E5 production/consumption/
// maintenance, then dispatches in input order. Dispatch has atomic full-cargo
// debit; rejected shipment neither vanishes nor materializes. Resident transit
// is a location store, not the separate in-flight cargo ledger. No external
// delivery exists beyond initial stock. All quantities are bounded fictional
// tokens; people schedules are supplied, not inferred or reconciled as moves.
func Run(in Input)(Result,error){
 loc,tech,err:=validate(in);if err!=nil{return Result{},err}
 var stocks [4]e4stock.Stock
 for i,l:=range loc{stocks[i]=l.Initial}
 active:=make([]bool,len(in.Shipments))
 out:=Result{EvidenceClass:"SYNTHETIC",Days:[]Day{},Limitation:"Scripted population, technologies, shipments and maintenance; no physical ecology, automatic demography, transportation feasibility or actual habitability prediction. Cargo and resident transit stores are distinct."}
 cargo:=e4stock.Stock{}
 total:=func() e4stock.Stock {x:=cargo;for _,s:=range stocks{x=add(x,s)};return x}
 for d:=1;d<=in.Days;d++{
  open:=total()
  day:=Day{Day:d,Locations:[]LocationDay{},Shipments:[]ShipmentEvent{}}
  var arrivals [4]e4stock.Stock
  for i,s:=range in.Shipments{if active[i]&&s.Arrive==d{
   var ok bool
   cargo,ok=sub(cargo,s.Quantity);if !ok{return Result{},fmt.Errorf("cargo custody")}
   arrivals[location(s.To)]=add(arrivals[location(s.To)],s.Quantity)
   active[i]=false;day.Shipments=append(day.Shipments,ShipmentEvent{s.ID,"ARRIVED"})
  }}
  for i,l:=range loc{
   input:=e5resource.Input{Stock:stocks[i],Population:l.Population[d-1],Workers:l.Workers[d-1],PerPerson:l.PerPerson,Delivery:arrivals[i],RepairCost:l.Maintenance}
   status:="NONE"
   if l.Recipe!=nil{
    status="READY";for _,p:=range l.Recipe.Requires{if tech[p]>=d{status="LOCKED";break}}
    if status=="READY"{r:=*l.Recipe;r.Requires=nil;input.Recipe=&r}
   }
   resources,err:=e5resource.Step(input);if err!=nil{return Result{},fmt.Errorf("day %d %s: %w",d,l.ID,err)}
   stocks[i]=resources.Closing
   day.Produced=add(day.Produced,resources.Ledger.Produced)
   day.Used=add(day.Used,add(resources.Ledger.Inputs,add(resources.Ledger.Consumed,resources.RepairSpent)))
   day.Locations=append(day.Locations,LocationDay{ID:l.ID,Population:input.Population,Workers:input.Workers,Status:status,Resources:resources,Closing:stocks[i]})
  }
  for i,s:=range in.Shipments{if s.Depart==d{
   from:=location(s.From)
   if rest,ok:=sub(stocks[from],s.Quantity);ok{
    stocks[from]=rest;active[i]=true;cargo=add(cargo,s.Quantity)
    day.Locations[from].Dispatched=add(day.Locations[from].Dispatched,s.Quantity)
    day.Locations[from].Closing=rest
    day.Shipments=append(day.Shipments,ShipmentEvent{s.ID,"DEPARTED"})
   }else{day.Shipments=append(day.Shipments,ShipmentEvent{s.ID,"BLOCKED"})}
  }}
  day.CargoInFlight=cargo
  day.CombinedClosing=total()
  if add(open,day.Produced)!=add(day.CombinedClosing,day.Used){return Result{},fmt.Errorf("global custody invariant day %d",d)}
  out.Days=append(out.Days,day)
 }
 return out,nil
}
