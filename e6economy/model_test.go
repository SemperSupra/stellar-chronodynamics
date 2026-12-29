package e6economy

import(
 "encoding/json"
 "os"
 "reflect"
 "testing"
 "github.com/SemperSupra/stellar-chronodynamics/e4stock"
)

func load(t *testing.T,name string)Input{
 t.Helper()
 b,err:=os.ReadFile("testdata/"+name+".json");if err!=nil{t.Fatal(err)}
 var in Input;if err=json.Unmarshal(b,&in);err!=nil{t.Fatal(err)}
 return in
}

func TestDelayedAndBlocked(t *testing.T){
 for _,name:=range []string{"delayed","blocked"}{
  t.Run(name,func(t *testing.T){
   in:=load(t,name);r,err:=Run(in);if err!=nil{t.Fatal(err)}
   b,err:=Run(in);if err!=nil||!reflect.DeepEqual(r,b){t.Fatal("not deterministic",err)}
   if len(r.Days)!=3||r.EvidenceClass!="SYNTHETIC"{t.Fatal(r)}
   wantStatus:=[]string{"LOCKED","READY","READY"}
   for i,d:=range r.Days{
    if d.Locations[0].Status!=wantStatus[i]||!d.Locations[0].Resources.RepairPaid||d.Locations[0].Resources.RepairSpent.Material!=1{t.Fatalf("day %d: %+v",i,d)}
    if d.Locations[0].Resources.Ledger.Demand.Food!=4||d.Locations[1].Resources.Ledger.Demand.Food!=1||d.Locations[2].Resources.Ledger.Demand.Food!=1{t.Fatalf("day %d demands",i)}
    if d.Locations[0].Resources.Ledger.Produced.Food!=[]int64{0,4,4}[i]{t.Fatalf("day %d production",i)}
   }
   if r.Days[1].Locations[1].Resources.Unmet.Food!=1||r.Days[2].Locations[2].Resources.Unmet.Food!=1||r.Days[2].Locations[3].Resources.Unmet.Food!=0{t.Fatal("local demand/shortfall")}
   if name=="delayed"{
    for i,d:=range r.Days{if d.CargoInFlight.Food!=[]int64{4,4,0}[i]||d.Locations[0].Closing.Food!=10{t.Fatal("cargo or stock",d)}}
    if r.Days[0].Shipments[0].Status!="DEPARTED"||r.Days[2].Shipments[0].Status!="ARRIVED"||r.Days[2].Locations[1].Closing.Food!=3{t.Fatal("delivery witness")}
   }else{
    for _,d:=range r.Days{if d.CargoInFlight!=(e4stock.Stock{})||d.Locations[0].Closing.Food!=14{t.Fatal("blocked shipment debit",d)}}
    if r.Days[0].Shipments[0].Status!="BLOCKED"||r.Days[2].Locations[1].Resources.Unmet.Food!=1||len(r.Days[2].Shipments)!=0{t.Fatal("blocked delivery appeared")}
   }
  })
 }
}

func TestPendingAndOrderedAtomicDispatch(t *testing.T){
 in:=load(t,"delayed");in.Shipments[0].Arrive=4
 in.Shipments=append(in.Shipments,Shipment{ID:"second",From:"colony",To:"fragment",Depart:1,Arrive:3,Quantity:e4stock.Stock{Food:12}})
 r,err:=Run(in);if err!=nil{t.Fatal(err)}
 if r.Days[0].Shipments[1].Status!="BLOCKED"||r.Days[2].CargoInFlight.Food!=4||r.Days[2].Locations[1].Resources.Unmet.Food!=1{t.Fatal("pending custody/priority",r)}
}

func TestRejectMalformedAndBounds(t *testing.T){
 cases:=[]func(*Input){
  func(x *Input){x.Days=0},func(x *Input){x.Locations=x.Locations[:3]},
  func(x *Input){x.Locations[0].ID="other"},func(x *Input){x.Locations[0].ID=x.Locations[1].ID},
  func(x *Input){x.Locations[0].Population[0]=-1},func(x *Input){x.Locations[0].Workers[0]=3},
  func(x *Input){x.Locations[0].PerPerson.Food=e4stock.MaxQuantity},
  func(x *Input){x.Locations[0].Maintenance.Material=-1},
  func(x *Input){x.Tech[0].UnlockDay=0},func(x *Input){x.Tech[0].Requires=[]string{x.Tech[0].ID}},
  func(x *Input){x.Locations[0].Recipe.Requires=[]string{"unknown"}},
  func(x *Input){x.Locations[0].Recipe.MaxRuns=0},
  func(x *Input){x.Shipments[0].Arrive=x.Shipments[0].Depart},
  func(x *Input){x.Shipments[0].To=x.Shipments[0].From},
  func(x *Input){x.Shipments[0].Quantity.Food=-1},
  func(x *Input){x.Shipments=append(x.Shipments,x.Shipments[0])},
 }
 for i,mutate:=range cases{in:=load(t,"delayed");mutate(&in);if _,err:=Run(in);err==nil{t.Fatalf("accepted malformed %d",i)}}
}

func TestMaintenanceBlockedWithoutPartialDebit(t *testing.T){
 in:=load(t,"delayed");in.Locations[0].Maintenance=e4stock.Stock{Material:100,Energy:2}
 r,err:=Run(in);if err!=nil{t.Fatal(err)}
 for _,d:=range r.Days{q:=d.Locations[0].Resources;if q.RepairPaid||q.RepairSpent!=(e4stock.Stock{})||q.Closing.Material!=6{t.Fatal("partial maintenance debit",q)}}
}
