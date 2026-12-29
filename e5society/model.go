// Package e5society implements a bounded fictional demographic and refuge
// ledger. All thresholds and scheduled transitions are scenario assumptions.
package e5society

import "fmt"

const (
 MaxPopulation int64 = 1_000_000_000
 MaxDamage int64 = 100
 MaxDay = 1_000_000
 MaxTravelDays = 365
)

// State keeps disjoint person custody and the productive-worker subset in each
// location. The remaining persons form a dependent cohort proxy; no individual
// ages or actual fertility/mortality prediction are represented.
type State struct {
 Day int `json:"day"`
 Colony int64 `json:"colony"`
 Refuge int64 `json:"refuge"`
 Transit int64 `json:"transit"`
 Fragment int64 `json:"fragment"`
 Damage int64 `json:"damage"`
 Births int64 `json:"cumulative_births"`
 Deaths int64 `json:"cumulative_deaths"`
 TransitArrival int `json:"transit_arrival"`
 TransitTo string `json:"transit_to"`
 ColonyWorkers int64 `json:"colony_workers"`
 RefugeWorkers int64 `json:"refuge_workers"`
 TransitWorkers int64 `json:"transit_workers"`
 FragmentWorkers int64 `json:"fragment_workers"`
 Generation int `json:"generation"`
}

// Action is an explicit scenario intervention for the next day. RepairPaid and
// TravelPaid are external cost receipts; Step neither prices nor debits them.
// TransferTo is "REFUGE" or "COLONY". TravelDays >=1 prevents teleportation.
// Births, deaths, maturity and fragmentation are scheduled narrative choices.
type Action struct {
 Day int `json:"day"`
 DamageShock int64 `json:"damage_shock"`
 MaintenanceDecay int64 `json:"maintenance_decay"`
 RepairRequested int64 `json:"repair_requested"`
 TransferRequested int64 `json:"transfer_requested"`
 TransferWorkers int64 `json:"transfer_workers"`
 Births int64 `json:"births"`
 Deaths int64 `json:"deaths"`
 DeathWorkers int64 `json:"death_workers"`
 Mature int64 `json:"mature"`
 FragmentRequested int64 `json:"fragment_requested"`
 FragmentWorkers int64 `json:"fragment_workers"`
 TransferTo string `json:"transfer_to"`
 TravelDays int `json:"travel_days"`
 RefugeCapacity int64 `json:"refuge_capacity"`
 RepairPaid bool `json:"repair_paid"`
 TravelPaid bool `json:"travel_paid"`
 AdvanceGeneration bool `json:"advance_generation"`
}

// Event records witnessed changes. Numeric values are specific to Kind, not
// interchangeable units. Before/After are a changed count or score.
type Event struct {
 Day int `json:"day"`
 Kind string `json:"kind"`
 Before int64 `json:"before"`
 After int64 `json:"after"`
}

type Result struct {
 State State `json:"state"`
 Events []Event `json:"events"`
 Stage string `json:"stage"`
 EvidenceClass string `json:"evidence_class"`
}

func within(x, max int64) bool { return x >= 0 && x <= max }
func cohort(n,w int64) bool {return within(n,MaxPopulation) && within(w,n)}
func total(s State) int64 { return s.Colony+s.Refuge+s.Transit+s.Fragment }
func workers(s State) int64 { return s.ColonyWorkers+s.RefugeWorkers+s.TransitWorkers+s.FragmentWorkers }
func clamp(x int64) int64 { if x<0 {return 0}; if x>MaxDamage{return MaxDamage}; return x }
func stage(s State) string {
 switch {
 case s.Colony==0: return "ABANDONED"
 case s.Damage>=50: return "CRISIS"
 case s.Damage>=20: return "STRAINED"
 default: return "STABLE"
 }
}
func validate(s State) error {
 if s.Day<0 || s.Day>=MaxDay || s.Generation<0 || s.Generation>MaxDay ||
  !cohort(s.Colony,s.ColonyWorkers) || !cohort(s.Refuge,s.RefugeWorkers) ||
  !cohort(s.Transit,s.TransitWorkers) || !cohort(s.Fragment,s.FragmentWorkers) ||
  total(s)>MaxPopulation || !within(s.Damage,MaxDamage) ||
  !within(s.Births,MaxPopulation) || !within(s.Deaths,MaxPopulation) {
  return fmt.Errorf("invalid bounded state")
 }
 if s.Transit==0 {
  if s.TransitArrival!=0 || s.TransitTo!="" {return fmt.Errorf("empty transit has a destination or arrival")}
 } else if s.TransitArrival<=s.Day || s.TransitArrival>MaxDay ||
    s.TransitArrival-s.Day>MaxTravelDays || (s.TransitTo!="REFUGE" && s.TransitTo!="COLONY"){
  return fmt.Errorf("invalid transit schedule")
 }
 return nil
}
func validateAction(s State,a Action) error {
 if a.Day!=s.Day+1 || !within(a.DamageShock,MaxDamage) ||
  !within(a.MaintenanceDecay,MaxDamage) || !within(a.RepairRequested,MaxDamage) ||
  !cohort(a.TransferRequested,a.TransferWorkers) || !cohort(a.Deaths,a.DeathWorkers) ||
  !cohort(a.FragmentRequested,a.FragmentWorkers) || !within(a.Births,MaxPopulation) ||
  !within(a.Mature,MaxPopulation) || !within(a.RefugeCapacity,MaxPopulation) {
  return fmt.Errorf("invalid action or nonconsecutive day")
 }
 reserved:=s.Refuge
 if s.TransitTo=="REFUGE" {reserved+=s.Transit}
 if reserved>a.RefugeCapacity {return fmt.Errorf("refuge capacity below existing and reserved custody")}
 if a.RepairPaid && a.RepairRequested==0 {return fmt.Errorf("repair receipt without request")}
 if a.TransferRequested==0 {
  if a.TransferTo!="" || a.TravelDays!=0 || a.TravelPaid {return fmt.Errorf("transfer metadata or receipt without request")}
 } else if (a.TransferTo!="REFUGE" && a.TransferTo!="COLONY") ||
  a.TravelDays<1 || a.TravelDays>MaxTravelDays || a.Day+a.TravelDays>MaxDay {
  return fmt.Errorf("invalid transfer timing or destination")
 }
 return nil
}

// Step performs: due arrival, shock/maintenance decay/paid repair, explicit
// demographics (births, deaths, maturation), fragmentation, paid departure,
// final invariants. Departures reserve refuge capacity. No partial result is
// returned on invalid input. Unpaid requests are witnessed blocked actions.
func Step(s State,a Action)(Result,error) {
 if err:=validate(s);err!=nil{return Result{},err}
 if err:=validateAction(s,a);err!=nil{return Result{},err}
 old:=s
 s.Day=a.Day
 events:=[]Event{}
 emit:=func(k string,before,after int64){events=append(events,Event{a.Day,k,before,after})}
 if s.Transit>0 && s.TransitArrival==a.Day {
  if s.TransitTo=="REFUGE" {
   before:=s.Refuge
   s.Refuge+=s.Transit;s.RefugeWorkers+=s.TransitWorkers
   emit("ARRIVE_REFUGE",before,s.Refuge)
  } else {
   before:=s.Colony
   s.Colony+=s.Transit;s.ColonyWorkers+=s.TransitWorkers
   emit("ARRIVE_COLONY",before,s.Colony)
  }
  s.Transit=0;s.TransitWorkers=0;s.TransitArrival=0;s.TransitTo=""
 }
 changeDamage:=func(k string,n int64){n=clamp(n);if s.Damage!=n{emit(k,s.Damage,n);s.Damage=n}}
 changeDamage("DAMAGE_SHOCK",s.Damage+a.DamageShock)
 changeDamage("MAINTENANCE_DECAY",s.Damage+a.MaintenanceDecay)
 if a.RepairRequested>0 {
  if a.RepairPaid {changeDamage("DAMAGE_REPAIRED",s.Damage-a.RepairRequested)} else {emit("REPAIR_BLOCKED_UNPAID",s.Damage,s.Damage)}
 }
 if a.AdvanceGeneration {
  if s.Generation>=MaxDay {return Result{},fmt.Errorf("generation bound exceeded")}
  before:=s.Generation;s.Generation++
  emit("GENERATION_ADVANCE",int64(before),int64(s.Generation))
 }
 if a.Births>0 {
  if s.Colony==0 || total(s)+a.Births>MaxPopulation || s.Births+a.Births>MaxPopulation {
   return Result{},fmt.Errorf("births exceed bounds or no resident colony")
  }
  before:=s.Colony;s.Colony+=a.Births;s.Births+=a.Births
  emit("BIRTHS_SCHEDULED",before,s.Colony)
 }
 if a.Deaths>0 {
  if a.DeathWorkers>s.ColonyWorkers || a.Deaths-a.DeathWorkers>s.Colony-s.ColonyWorkers ||
   s.Deaths+a.Deaths>MaxPopulation {return Result{},fmt.Errorf("deaths exceed cohort")}
  before:=s.Colony;s.Colony-=a.Deaths;s.ColonyWorkers-=a.DeathWorkers;s.Deaths+=a.Deaths
  emit("DEATHS_SCHEDULED",before,s.Colony)
 }
 if a.Mature>0 {
  if a.Mature>s.Colony-s.ColonyWorkers {return Result{},fmt.Errorf("maturation exceeds dependent cohort")}
  before:=s.ColonyWorkers;s.ColonyWorkers+=a.Mature
  emit("MATURATION_SCHEDULED",before,s.ColonyWorkers)
 }
 if a.FragmentRequested>0 {
  n,w:=a.FragmentRequested,a.FragmentWorkers
  if w>s.ColonyWorkers || n-w>s.Colony-s.ColonyWorkers {return Result{},fmt.Errorf("fragment exceeds cohorts")}
  before:=s.Fragment;s.Colony-=n;s.ColonyWorkers-=w;s.Fragment+=n;s.FragmentWorkers+=w
  emit("FRAGMENT_CUSTODY",before,s.Fragment)
 }
 if a.TransferRequested>0 {
  if !a.TravelPaid {
   emit("TRANSFER_BLOCKED_UNPAID",0,0)
  } else {
   if s.Transit!=0 {return Result{},fmt.Errorf("paid departure with active voyage")}
   n,w:=a.TransferRequested,a.TransferWorkers
   if a.TransferTo=="REFUGE" {
    if w>s.ColonyWorkers || n-w>s.Colony-s.ColonyWorkers || s.Refuge+n>a.RefugeCapacity {
     return Result{},fmt.Errorf("paid refuge departure exceeds cohort or capacity")
    }
    s.Colony-=n;s.ColonyWorkers-=w
    emit("DEPART_TO_REFUGE",0,n)
   } else {
    if w>s.RefugeWorkers || n-w>s.Refuge-s.RefugeWorkers {
     return Result{},fmt.Errorf("paid colony departure exceeds refuge cohort")
    }
    s.Refuge-=n;s.RefugeWorkers-=w
    emit("DEPART_TO_COLONY",0,n)
   }
   s.Transit,s.TransitWorkers=n,w
   s.TransitArrival,s.TransitTo=a.Day+a.TravelDays,a.TransferTo
  }
 }
 if total(s)!=total(old)+a.Births-a.Deaths || workers(s)!=workers(old)-a.DeathWorkers+a.Mature ||
  !cohort(s.Colony,s.ColonyWorkers)||!cohort(s.Refuge,s.RefugeWorkers)||
  !cohort(s.Transit,s.TransitWorkers)||!cohort(s.Fragment,s.FragmentWorkers) {
  return Result{},fmt.Errorf("person/worker custody reconciliation failed")
 }
 return Result{State:s,Events:events,Stage:stage(s),EvidenceClass:"SYNTHETIC"},nil
}
