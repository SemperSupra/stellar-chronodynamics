package e4stock

import (
	"reflect"
	"testing"
)

func TestFiveResourceLedgerAndDelivery(t *testing.T) {
	in:=Input{Days:3,Initial:Stock{2,4,6,8,10},Demand:Stock{3,3,3,3,3},Deliveries:[]Delivery{{2,Stock{4,5,6,7,8}},{2,Stock{1,1,1,1,1}}}}
	got,err:=Run(in);if err!=nil {t.Fatal(err)}
	wantStock:=[]Stock{{0,1,3,5,7},{2,4,7,10,13},{0,1,4,7,10}}
	wantUnmet:=[]Stock{{1,0,0,0,0},{},{1,0,0,0,0}}
	for i,d:=range got.Days {
		if d.Stock!=wantStock[i] || d.Unmet!=wantUnmet[i] {t.Fatalf("day %d: %+v",i+1,d)}
		checkLedger(t,d)
	}
	again,err:=Run(in);if err!=nil || !reflect.DeepEqual(got,again) {t.Fatalf("nondeterministic result: %v",err)}
}
func checkLedger(t *testing.T,d Day) {
	t.Helper()
	// Separate per-component equation, not the model's arithmetic helpers.
	a,b,c:=d.Opening.values(),d.Delivered.values(),d.Produced.values()
	x,y,z:=d.Stock.values(),d.Inputs.values(),d.Consumed.values()
	need,short:=d.Demand.values(),d.Unmet.values()
	for i:=0;i<5;i++ {
		if a[i]+b[i]+c[i]!=x[i]+y[i]+z[i] || need[i]!=short[i]+z[i] || x[i]<0 {t.Fatalf("day=%d resource=%d ledger",d.Day,i)}
	}
}
func TestTechnologyChainProductionPriorityAndShortfall(t *testing.T) {
	in:=Input{
		Days:4,Initial:Stock{0,6,8,0,3},Demand:Stock{2,0,0,1,0},
		Technologies:[]Technology{{"advanced",3,[]string{"basic"}},{"basic",2,nil}},
		Recipes:[]Recipe{
			{"farm",[]string{"basic"},Stock{0,1,1,0,0},Stock{2,0,0,0,0},3},
			{"oxygen",[]string{"advanced"},Stock{0,1,1,0,1},Stock{0,0,0,2,0},2},
		},
		Deliveries:[]Delivery{{3,Stock{0,2,3,0,0}}},
	}
	got,err:=Run(in);if err!=nil {t.Fatal(err)}
	want:=[]Stock{{0,6,8,0,3},{4,3,5,0,3},{8,0,3,3,1},{6,0,3,2,1}}
	wantShort:=[]Stock{{2,0,0,1,0},{0,0,0,1,0},{},{}}
	status:=[][2]string{{"TECH_LOCKED","TECH_LOCKED"},{"FULL","TECH_LOCKED"},{"FULL","FULL"},{"RESOURCE_STARVED","RESOURCE_STARVED"}}
	for i,d:=range got.Days {
		if d.Stock!=want[i] || d.Unmet!=wantShort[i] || d.Production[0].Status!=status[i][0] || d.Production[1].Status!=status[i][1] {t.Fatalf("day %d: %+v",i+1,d)}
		checkLedger(t,d)
	}
}
func TestBottleneckEveryResource(t *testing.T) {
	for i:=0;i<5;i++ {
		var have,need [5]int64
		for j:=range have {have[j]=100;need[j]=2}
		have[i]=5
		got,err:=Run(Input{Days:1,Initial:vector(have),Recipes:[]Recipe{{ID:"r",Input:vector(need),Output:Stock{Food:1},MaxRuns:8}}})
		if err!=nil {t.Fatal(err)}
		d:=got.Days[0]
		if d.Production[0].Runs!=2 || d.Production[0].Status!="PARTIAL" {t.Fatalf("resource %d: %+v",i,d)}
		checkLedger(t,d)
	}
}
func TestProductionNoIntraRecipeRecursion(t *testing.T) {
	got,err:=Run(Input{Days:2,Initial:Stock{Material:1},Recipes:[]Recipe{
		{ID:"first",Input:Stock{Material:1},Output:Stock{Material:2},MaxRuns:10},
		{ID:"next",Input:Stock{Material:1},Output:Stock{Water:1},MaxRuns:1},
	}})
	if err!=nil {t.Fatal(err)}
	for i,d:=range got.Days {
		if d.Production[0].Runs!=1 || d.Production[1].Runs!=1 || d.Stock.Material!=1 || d.Stock.Water!=int64(i+1) {t.Fatal(d)}
		checkLedger(t,d)
	}
}
func TestMaximumBoundedArithmetic(t *testing.T) {
	in:=Input{Days:MaxDays,Initial:Stock{Material:MaxQuantity},Demand:Stock{Food:MaxQuantity}}
	in.Deliveries=make([]Delivery,MaxDeliveries)
	for i:=range in.Deliveries {in.Deliveries[i]=Delivery{1,Stock{Material:MaxQuantity}}}
	in.Recipes=make([]Recipe,MaxRecipes)
	for i:=range in.Recipes {in.Recipes[i]=Recipe{ID:string(rune('A'+i)),Input:Stock{Material:1},Output:Stock{Food:MaxQuantity},MaxRuns:MaxRuns}}
	got,err:=Run(in);if err!=nil {t.Fatal(err)}
	for _,d:=range got.Days {checkLedger(t,d)}
	want:=int64(MaxDays)*(MaxQuantity*int64(MaxRecipes)*MaxRuns-MaxQuantity)
	if got.Days[MaxDays-1].Stock.Food!=want {t.Fatalf("got %d want %d",got.Days[MaxDays-1].Stock.Food,want)}
}
func TestInvalidInputRejectedAtomically(t *testing.T) {
	recipe:=Recipe{ID:"r",Input:Stock{Food:1},Output:Stock{Water:1},MaxRuns:1}
	cases:=map[string]Input{
		"zero-days":{Days:0},
		"excess-days":{Days:MaxDays+1},
		"negative-stock":{Days:1,Initial:Stock{Oxygen:-1}},
		"excess-demand":{Days:1,Demand:Stock{Energy:MaxQuantity+1}},
		"negative-delivery":{Days:1,Deliveries:[]Delivery{{1,Stock{Food:-1}}}},
		"future-delivery":{Days:1,Deliveries:[]Delivery{{2,Stock{Food:1}}}},
		"zero-day-delivery":{Days:1,Deliveries:[]Delivery{{0,Stock{Food:1}}}},
		"duplicate-tech":{Days:1,Technologies:[]Technology{{"a",1,nil},{"a",2,nil}}},
		"unknown-tech":{Days:1,Technologies:[]Technology{{"a",1,[]string{"b"}}}},
		"same-day-tech":{Days:1,Technologies:[]Technology{{"a",1,[]string{"b"}},{"b",1,nil}}},
		"cyclic-tech":{Days:1,Technologies:[]Technology{{"a",1,[]string{"b"}},{"b",2,[]string{"a"}}}},
		"duplicate-prerequisite":{Days:1,Technologies:[]Technology{{"a",2,[]string{"b","b"}},{"b",1,nil}}},
		"unknown-recipe-prerequisite":{Days:1,Recipes:[]Recipe{{ID:"r",Requires:[]string{"x"},Input:Stock{Food:1},Output:Stock{Water:1},MaxRuns:1}}},
		"duplicate-recipe":{Days:1,Recipes:[]Recipe{recipe,recipe}},
		"zero-recipe-input":{Days:1,Recipes:[]Recipe{{ID:"r",Output:Stock{Water:1},MaxRuns:1}}},
		"zero-recipe-output":{Days:1,Recipes:[]Recipe{{ID:"r",Input:Stock{Water:1},MaxRuns:1}}},
		"zero-capacity":{Days:1,Recipes:[]Recipe{{ID:"r",Input:Stock{Food:1},Output:Stock{Water:1}}}},
		"excess-capacity":{Days:1,Recipes:[]Recipe{{ID:"r",Input:Stock{Food:1},Output:Stock{Water:1},MaxRuns:MaxRuns+1}}},
		"negative-recipe-output":{Days:1,Recipes:[]Recipe{{ID:"r",Input:Stock{Food:1},Output:Stock{Water:-1},MaxRuns:1}}},
	}
	for name,in:=range cases {
		t.Run(name,func(t *testing.T){
			got,err:=Run(in);if err==nil || got.Days!=nil || got.EvidenceClass!="" {t.Fatalf("not atomic refusal: %+v %v",got,err)}
		})
	}
}
