// Package e4history composes synthetic stock and resilience witnesses into
// a deterministic, evidence-indexed story outline, not causal inference.
package e4history

import (
 "fmt"
 "github.com/SemperSupra/stellar-chronodynamics/e4stock"
 "github.com/SemperSupra/stellar-chronodynamics/e4eco"
)

type Input struct {
 Stock e4stock.Input `json:"stock"`
 Ecology e4eco.Input `json:"ecology"`
}
type Beat struct {
 Day int `json:"day"`
 Kind string `json:"kind"`
 Text string `json:"text"`
 StockIndex int `json:"stock_index"`
 EcologyIndex int `json:"ecology_index"`
}
type Result struct {
 EvidenceClass string `json:"evidence_class"`
 Stock e4stock.Result `json:"stock"`
 Ecology e4eco.Result `json:"ecology"`
 Beats []Beat `json:"beats"`
 Limitation string `json:"limitation"`
}
func Run(in Input) (Result,error) {
 s,err:=e4stock.Run(in.Stock); if err!=nil{return Result{},err}
 if len(in.Ecology.Days)!=len(s.Days){return Result{},fmt.Errorf("ecology schedule must cover each stock day")}
 // Never accept contradictory externally supplied deficits; derive the sole
 // shortfall interface from the actual resource ledger.
 eco:=in.Ecology
 eco.Days=append([]e4eco.Observation(nil),eco.Days...)
 for i,d:=range s.Days {
  o:=&eco.Days[i]
  if o.Day!=d.Day || o.Shortfall!=[5]int64{} {return Result{},fmt.Errorf("ecology day mismatch or supplied shortfall; derived only")}
  u:=d.Unmet
  o.Shortfall=[5]int64{u.Food,u.Water,u.Energy,u.Oxygen,u.Material}
 }
 e,err:=e4eco.Run(eco); if err!=nil{return Result{},err}
 if len(e.Days)!=len(s.Days){return Result{},fmt.Errorf("ecology result length mismatch")}
 r:=Result{EvidenceClass:"SYNTHETIC",Stock:s,Ecology:e,Beats:[]Beat{},Limitation:"Fictional policy and recipes. Events are contemporaneous model witnesses, not empirical causation, survival predictions or real habitability."}
 prevStage:=""
 prevShort:=false
 prevTech:=map[string]bool{}
 for i,d:=range s.Days {
  x:=e.Days[i]
  if x.Day!=d.Day{return Result{},fmt.Errorf("result chronology mismatch")}
  add:=func(kind,body string){r.Beats=append(r.Beats,Beat{d.Day,kind,body,i,i})}
  u:=d.Unmet
  shortage:=u.Food>0||u.Water>0||u.Energy>0||u.Oxygen>0||u.Material>0
  if shortage&&!prevShort {add("RESOURCE_SHORTFALL","At least one modeled resource demand went unmet.")}
  if !shortage&&prevShort {add("RESOURCE_DEMAND_MET","All five modeled demands were met this day after a shortage.")}
  for _,id:=range d.Technologies {if !prevTech[id] {add("TECH_AVAILABLE","Scripted technology became available: "+id);prevTech[id]=true}}
  if x.Stage!=prevStage {add("RESILIENCE_STAGE","Fictional resilience state: "+x.Stage+".")}
  for _,j:=range x.EventIndices {
   if j<0||j>=len(e.Events)||e.Events[j].Day!=x.Day{return Result{},fmt.Errorf("invalid ecology witness index")}
   switch e.Events[j].Kind {
   case "EVACUATED":add("TRANSFER_TO_REFUGE","Modeled refuge population increased.")
   case "RETURNED":add("TRANSFER_TO_COLONY","Modeled colony population increased.")
   case "RETURN_BLOCKED":add("RETURN_BLOCKED","Fictional policy blocked a requested return.")
   case "REPAIR_BLOCKED":add("REPAIR_BLOCKED","Fictional policy blocked a requested repair.")
   case "DAMAGE_REPAIRED":add("DAMAGE_REPAIRED","Modeled infrastructure damage decreased.")
   }
  }
  prevStage=x.Stage;prevShort=shortage
 }
 return r,nil
}
