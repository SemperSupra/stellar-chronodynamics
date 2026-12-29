package e5resource

import (
 "encoding/json"
 "os"
 "reflect"
 "testing"

 "github.com/SemperSupra/stellar-chronodynamics/e4stock"
 "github.com/SemperSupra/stellar-chronodynamics/integrated"
)

func scenario(t *testing.T) integrated.Scenario {
 t.Helper()
 b,err:=os.ReadFile("../fixtures/integrated-timely.json");if err!=nil{t.Fatal(err)}
 var s integrated.Scenario
 if err=json.Unmarshal(b,&s);err!=nil{t.Fatal(err)}
 return s
}

func TestHandoffExactLedger(t *testing.T){
 s:=scenario(t)
 x,err:=Handoff(s,19)
 if err!=nil{t.Fatal(err)}
 want:=e4stock.Stock{Food:5,Water:6,Energy:13,Oxygen:19,Material:7}
 if x.Stock!=want||x.Population!=4||x.FirstDay!=10||x.ExternalOxygen!=19||x.Founding.Colony.Labor!=6||x.Founding.SourcePeople!=8||x.Founding.Stage!="COMMISSIONED"{t.Fatalf("bad witness: %+v",x)}
}

func TestHandoffGates(t *testing.T){
 for _,c:=range []struct{name string;change func(*integrated.Scenario);oxygen int64}{
  {"waiting",func(s *integrated.Scenario){s.Days=1},0},
  {"transit",func(s *integrated.Scenario){s.Days=2},0},
  {"cargo",func(s *integrated.Scenario){s.Days=6},0},
  {"blocked",func(s *integrated.Scenario){s.Founding.Commission.Input.Material=16},0},
  {"bad oxygen",func(s *integrated.Scenario){},-1},
  {"large oxygen",func(s *integrated.Scenario){},e4stock.MaxQuantity+1},
 }{
  t.Run(c.name,func(t *testing.T){s:=scenario(t);c.change(&s);r,err:=Handoff(s,c.oxygen);if err==nil||!reflect.DeepEqual(r,Opening{}){t.Fatalf("expected atomic refusal: %+v %v",r,err)}})
 }
}

func fixture()Input {
 return Input{
  Stock:e4stock.Stock{Food:4,Water:8,Energy:10,Oxygen:9,Material:5},
  Population:3,Workers:2,PerPerson:e4stock.Stock{Food:1,Water:2,Energy:1,Oxygen:2},
  Delivery:e4stock.Stock{Food:1},
  RepairCost:e4stock.Stock{Energy:3,Material:2},
  TravelCost:e4stock.Stock{Energy:4,Material:1},
  Recipe:&e4stock.Recipe{ID:"fictional_farm",Input:e4stock.Stock{Energy:1,Material:1},Output:e4stock.Stock{Food:2},MaxRuns:5},
 }
}

func TestPopulationProductionCostsIndependentTrace(t *testing.T){
 x,err:=Step(fixture());if err!=nil{t.Fatal(err)}
 want:=e4stock.Stock{Food:6,Water:2,Energy:2,Oxygen:3,Material:1}
 if x.Closing!=want||x.Unmet!=(e4stock.Stock{})||!x.RepairPaid||x.TravelPaid||x.RepairSpent!=(e4stock.Stock{Energy:3,Material:2})||x.TravelSpent!=(e4stock.Stock{}){t.Fatalf("wrong witness %+v",x)}
 if len(x.Ledger.Production)!=1||x.Ledger.Production[0].Runs!=2||x.Ledger.Stock!=(e4stock.Stock{Food:6,Water:2,Energy:5,Oxygen:3,Material:3}){t.Fatalf("incorrect ledger %+v",x)}
 again,err:=Step(fixture());if err!=nil||!reflect.DeepEqual(x,again){t.Fatal("not deterministic")}
}

func TestResourceAndWorkerControls(t *testing.T){
 a:=fixture();a.Population=5;a.Workers=0
 r,err:=Step(a);if err!=nil{t.Fatal(err)}
 if r.Unmet!=(e4stock.Stock{Water:2,Oxygen:1})||len(r.Ledger.Production)!=0{t.Fatalf("demand/production %+v",r)}
 a=fixture();a.Population=0;a.Workers=0;a.RepairCost=e4stock.Stock{};a.TravelCost=e4stock.Stock{}
 r,err=Step(a);if err!=nil{t.Fatal(err)}
 if r.Ledger.Demand!=(e4stock.Stock{})||r.RepairPaid||r.TravelPaid{t.Fatalf("empty action accepted %+v",r)}
 a=fixture();a.TravelCost=e4stock.Stock{Energy:2,Material:1}
 r,err=Step(a);if err!=nil||!r.RepairPaid||!r.TravelPaid||r.Closing.Energy!=0||r.Closing.Material!=0{t.Fatalf("exact costs %+v %v",r,err)}
 a=fixture();a.RepairCost=e4stock.Stock{Energy:6,Material:1};a.TravelCost=e4stock.Stock{Energy:5,Material:3}
 r,err=Step(a);if err!=nil||r.RepairPaid||!r.TravelPaid||r.Closing.Energy!=0||r.Closing.Material!=0{t.Fatalf("partial debit %+v %v",r,err)}
}

func TestInvalidStepAtomic(t *testing.T){
 cases:=[]struct{name string;change func(*Input)}{
 {"negative population",func(a *Input){a.Population=-1}},
 {"population overflow",func(a *Input){a.Population=MaxPopulation+1}},
 {"extra workers",func(a *Input){a.Workers=a.Population+1}},
 {"negative worker",func(a *Input){a.Workers=-1}},
 {"negative stock",func(a *Input){a.Stock.Food=-1}},
 {"negative cost",func(a *Input){a.TravelCost.Material=-1}},
 {"negative delivery",func(a *Input){a.Delivery.Water=-1}},
 {"demand product",func(a *Input){a.PerPerson.Material=e4stock.MaxQuantity}},
 {"prerequisite",func(a *Input){a.Recipe.Requires=[]string{"not-admitted"}}},
 {"recipe capacity",func(a *Input){a.Recipe.MaxRuns=e4stock.MaxRuns+1}},
 {"no worker invalid recipe",func(a *Input){a.Workers=0;a.Recipe.ID=""}},
 {"next-day capacity",func(a *Input){a.Stock.Food=e4stock.MaxQuantity;a.Delivery.Food=100}},
 }
 for _,c:=range cases{t.Run(c.name,func(t *testing.T){a:=fixture();c.change(&a);r,err:=Step(a);if err==nil||!reflect.DeepEqual(r,Result{}){t.Fatalf("accepted invalid step %+v %v",r,err)}})}
}
