package e5society

import ("reflect"; "testing")

func TestCustodyAndCohortJourney(t *testing.T) {
 s:=State{Colony:8,ColonyWorkers:5}
 actions:=[]Action{
  {Day:1,RefugeCapacity:4,DamageShock:40,MaintenanceDecay:20,RepairRequested:10,
   TransferRequested:4,TransferWorkers:2,TransferTo:"REFUGE",TravelDays:2,TravelPaid:true},
  {Day:2,RefugeCapacity:4,MaintenanceDecay:5,RepairRequested:30,RepairPaid:true,Births:1,Mature:1,AdvanceGeneration:true},
  {Day:3,RefugeCapacity:4,RepairRequested:35,RepairPaid:true,FragmentRequested:2,FragmentWorkers:1,
   TransferRequested:3,TransferWorkers:2,TransferTo:"COLONY",TravelDays:1,TravelPaid:true},
  {Day:4,RefugeCapacity:4,Deaths:1,DeathWorkers:1,AdvanceGeneration:true},
 }
 // Colony/worker, refuge/worker, transit/worker, fragment/worker, damage, generation.
 expected:=[][10]int64{
  {4,3,0,0,4,2,0,0,60,0},
  {5,4,0,0,4,2,0,0,35,1},
  {3,3,1,0,3,2,2,1,0,1},
  {5,4,1,0,0,0,2,1,0,2},
 }
 stages:=[]string{"CRISIS","STRAINED","STABLE","STABLE"}
 for i,a:=range actions{
  got,err:=Step(s,a);if err!=nil{t.Fatalf("day %d: %v",a.Day,err)}
  replay,err:=Step(s,a);if err!=nil || !reflect.DeepEqual(got,replay){t.Fatalf("day %d non-repeatable",a.Day)}
  q:=got.State
  vector:=[10]int64{q.Colony,q.ColonyWorkers,q.Refuge,q.RefugeWorkers,q.Transit,q.TransitWorkers,q.Fragment,q.FragmentWorkers,q.Damage,int64(q.Generation)}
  if vector!=expected[i]||got.Stage!=stages[i]||got.EvidenceClass!="SYNTHETIC"{t.Fatalf("day %d vector=%v stage=%s",a.Day,vector,got.Stage)}
  if q.Colony+q.Refuge+q.Transit+q.Fragment!=8+q.Births-q.Deaths {t.Fatal("population custody")}
  for _,e:=range got.Events{if e.Day!=a.Day{t.Fatal("event chronology")}}
  s=q
 }
}

func TestCostsAndTravelTiming(t *testing.T) {
 s:=State{Colony:4,ColonyWorkers:2,Damage:60}
 a:=Action{Day:1,RefugeCapacity:4,RepairRequested:60,
  TransferTo:"REFUGE",TransferRequested:4,TransferWorkers:2,TravelDays:2}
 r,err:=Step(s,a)
 if err!=nil||r.State.Colony!=4||r.State.Transit!=0||r.State.Damage!=60||len(r.Events)!=2||r.Events[0].Kind!="REPAIR_BLOCKED_UNPAID"||r.Events[1].Kind!="TRANSFER_BLOCKED_UNPAID" {t.Fatalf("unpaid: %+v %v",r,err)}
 a.RepairPaid=true;a.TravelPaid=true
 r,err=Step(s,a);if err!=nil||r.State.Colony!=0||r.Stage!="ABANDONED"||r.State.Transit!=4||r.State.Refuge!=0||r.State.TransitArrival!=3||r.State.Damage!=0 {t.Fatalf("departure %+v %v",r,err)}
 r,err=Step(r.State,Action{Day:2,RefugeCapacity:4});if err!=nil||r.State.Transit!=4||r.State.Refuge!=0 {t.Fatalf("before arrival %+v %v",r,err)}
 r,err=Step(r.State,Action{Day:3,RefugeCapacity:4});if err!=nil||r.State.Transit!=0||r.State.Refuge!=4||r.State.RefugeWorkers!=2||r.State.TransitArrival!=0||r.State.TransitTo!="" {t.Fatalf("arrival %+v %v",r,err)}
}

func TestRejectInvalidAtomically(t *testing.T){
 base:=State{Colony:4,ColonyWorkers:2}
 tests:=[]struct{name string;s State;a Action}{
  {"negative day",base,Action{Day:-1}},
  {"day skipped",base,Action{Day:2}},
  {"damage overflow",base,Action{Day:1,DamageShock:101}},
  {"negative decay",base,Action{Day:1,MaintenanceDecay:-1}},
  {"repair metadata",base,Action{Day:1,RepairPaid:true}},
  {"travel metadata",base,Action{Day:1,TransferTo:"REFUGE"}},
  {"travel receipt",base,Action{Day:1,TravelPaid:true}},
  {"bad target",base,Action{Day:1,TransferRequested:1,TransferTo:"OTHER",TravelDays:1}},
  {"zero travel",base,Action{Day:1,TransferRequested:1,TransferTo:"REFUGE"}},
  {"travel horizon",base,Action{Day:1,TransferRequested:1,TransferTo:"REFUGE",TravelDays:366}},
  {"refuge bound",base,Action{Day:1,TransferRequested:1,TransferTo:"REFUGE",TravelDays:1,TravelPaid:true}},
  {"cohort overflow",base,Action{Day:1,TransferRequested:3,TransferWorkers:3,TransferTo:"REFUGE",TravelDays:1,TravelPaid:true,RefugeCapacity:3}},
  {"return exceeds refuge",base,Action{Day:1,TransferRequested:1,TransferTo:"COLONY",TravelDays:1,TravelPaid:true}},
  {"negative birth",base,Action{Day:1,Births:-1}},
  {"dependent deaths exceed",base,Action{Day:1,Deaths:3}},
  {"worker deaths exceed",base,Action{Day:1,Deaths:3,DeathWorkers:3}},
  {"maturity exceeds",base,Action{Day:1,Mature:3}},
  {"fragment exceeds",base,Action{Day:1,FragmentRequested:3}},
  {"fragment workers exceed",base,Action{Day:1,FragmentRequested:3,FragmentWorkers:3}},
  {"empty colony births",State{},Action{Day:1,Births:1}},
  {"max population",State{Colony:MaxPopulation},Action{Day:1,Births:1}},
  {"invalid initial workers",State{Colony:4,ColonyWorkers:5},Action{Day:1}},
  {"forged transit",State{Transit:1},Action{Day:1}},
  {"stale transit",State{Day:1,Transit:1,TransitArrival:1,TransitTo:"REFUGE"},Action{Day:2,RefugeCapacity:1}},
  {"reserved space",State{Transit:1,TransitArrival:2,TransitTo:"REFUGE"},Action{Day:1}},
  {"voyage active",State{Colony:4,Transit:1,TransitArrival:2,TransitTo:"REFUGE"},Action{Day:1,TransferRequested:1,TransferTo:"REFUGE",TravelDays:1,TravelPaid:true,RefugeCapacity:2}},
  {"generation overflow",State{Generation:MaxDay,Colony:4},Action{Day:1,AdvanceGeneration:true}},
 }
 for _,x:=range tests{t.Run(x.name,func(t *testing.T){r,err:=Step(x.s,x.a);if err==nil||!reflect.DeepEqual(r,Result{}){t.Fatalf("not atomic: %+v %v",r,err)}})}
}

func TestDamageBoundaries(t *testing.T){
 for _,x:=range []struct{damage,shock,decay,repair,want int64;stage string}{
  {0,0,0,0,0,"STABLE"},{19,0,0,0,19,"STABLE"},{20,0,0,0,20,"STRAINED"},
  {49,0,0,0,49,"STRAINED"},{50,0,0,0,50,"CRISIS"},
  {90,50,100,0,100,"CRISIS"},{90,50,100,100,0,"STABLE"},
 }{
  r,e:=Step(State{Colony:1,Damage:x.damage},Action{Day:1,DamageShock:x.shock,MaintenanceDecay:x.decay,RepairRequested:x.repair,RepairPaid:x.repair>0})
  if e!=nil||r.State.Damage!=x.want||r.Stage!=x.stage{t.Fatalf("boundary %+v %+v %v",x,r,e)}
 }
}
