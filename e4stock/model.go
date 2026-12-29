// Package e4stock provides a bounded fictional multi-resource stock-flow and
// technology-gated production ledger. Outputs are arithmetic witnesses, not
// physical chemistry, engineering, nutritional or survival predictions.
package e4stock

import (
	"fmt"
	"strings"
)

const (
	MaxDays = 365
	MaxQuantity = int64(1000000000)
	MaxRuns = int64(1000)
	MaxDeliveries = 4096
	MaxRecipes = 64
	MaxTechnologies = 64
)

// Stock records integral synthetic resource quantities; components use their
// own units and must never be added across resource dimensions.
type Stock struct {
	Food int64 `json:"food"`
	Water int64 `json:"water"`
	Energy int64 `json:"energy"`
	Oxygen int64 `json:"oxygen"`
	Material int64 `json:"material"`
}

func (s Stock) values() [5]int64 { return [5]int64{s.Food,s.Water,s.Energy,s.Oxygen,s.Material} }
func vector(a [5]int64) Stock { return Stock{a[0],a[1],a[2],a[3],a[4]} }
func (s Stock) add(t Stock) Stock {
	a,b:=s.values(),t.values()
	for i:=range a { a[i]+=b[i] }
	return vector(a)
}
func (s Stock) sub(t Stock) Stock {
	a,b:=s.values(),t.values()
	for i:=range a { a[i]-=b[i] }
	return vector(a)
}
func (s Stock) mul(n int64) Stock {
	a:=s.values()
	for i:=range a { a[i]*=n }
	return vector(a)
}
func (s Stock) minimum(t Stock) Stock {
	a,b:=s.values(),t.values()
	for i:=range a { if b[i]<a[i] { a[i]=b[i] } }
	return vector(a)
}
func valid(s Stock, ceiling int64) bool {
	for _,x:=range s.values() { if x<0 || x>ceiling { return false } }
	return true
}
func nonnegative(s Stock) bool {
	for _,x:=range s.values() { if x<0 { return false } }
	return true
}

type Delivery struct {
	Day int `json:"day"`
	Quantity Stock `json:"quantity"`
}
type Technology struct {
	ID string `json:"id"`
	UnlockDay int `json:"unlock_day"`
	Requires []string `json:"requires"`
}
type Recipe struct {
	ID string `json:"id"`
	Requires []string `json:"requires"`
	Input Stock `json:"input"`
	Output Stock `json:"output"`
	MaxRuns int64 `json:"max_runs"`
}
type Input struct {
	Days int `json:"days"`
	Initial Stock `json:"initial"`
	Demand Stock `json:"demand"`
	Deliveries []Delivery `json:"deliveries"`
	Technologies []Technology `json:"technologies"`
	Recipes []Recipe `json:"recipes"`
}
type Production struct {
	ID string `json:"id"`
	Runs int64 `json:"runs"`
	Status string `json:"status"`
}
type Day struct {
	Day int `json:"day"`
	Opening Stock `json:"opening"`
	Delivered Stock `json:"delivered"`
	Produced Stock `json:"produced"`
	Inputs Stock `json:"inputs"`
	Demand Stock `json:"demand"`
	Consumed Stock `json:"consumed"`
	Unmet Stock `json:"unmet"`
	Stock Stock `json:"stock"`
	Production []Production `json:"production"`
	Technologies []string `json:"technologies"`
}
type Result struct {
	EvidenceClass string `json:"evidence_class"`
	Days []Day `json:"days"`
}

func idValid(id string) bool { return len(id)>0 && len(id)<=64 && strings.TrimSpace(id)==id }
func checkRefs(refs []string, ids map[string]int, prior int) error {
	if len(refs)>MaxTechnologies { return fmt.Errorf("too many technology prerequisites") }
	seen:=map[string]bool{}
	for _,r:=range refs {
		d,exists:=ids[r]
		if !exists || seen[r] { return fmt.Errorf("unknown or repeated technology prerequisite %q",r) }
		if prior>0 && d>=prior { return fmt.Errorf("technology prerequisite %q must unlock strictly earlier",r) }
		seen[r]=true
	}
	return nil
}

func validate(in Input) error {
	if in.Days<1 || in.Days>MaxDays { return fmt.Errorf("days must be in [1,%d]",MaxDays) }
	if !valid(in.Initial,MaxQuantity) || !valid(in.Demand,MaxQuantity) { return fmt.Errorf("invalid initial stock or demand") }
	if len(in.Deliveries)>MaxDeliveries || len(in.Technologies)>MaxTechnologies || len(in.Recipes)>MaxRecipes { return fmt.Errorf("schedule capacity exceeded") }
	for _,d:=range in.Deliveries {
		if d.Day<1 || d.Day>in.Days || !valid(d.Quantity,MaxQuantity) { return fmt.Errorf("invalid delivery") }
	}
	tech:=map[string]int{}
	for _,t:=range in.Technologies {
		if !idValid(t.ID) || tech[t.ID]!=0 || t.UnlockDay<1 || t.UnlockDay>MaxDays { return fmt.Errorf("invalid or duplicate technology") }
		tech[t.ID]=t.UnlockDay
	}
	for _,t:=range in.Technologies {
		if err:=checkRefs(t.Requires,tech,t.UnlockDay);err!=nil { return err }
	}
	seen:=map[string]bool{}
	for _,r:=range in.Recipes {
		if !idValid(r.ID) || seen[r.ID] { return fmt.Errorf("invalid or duplicate recipe") }
		seen[r.ID]=true
		if !valid(r.Input,MaxQuantity) || !valid(r.Output,MaxQuantity) || r.Input==(Stock{}) || r.Output==(Stock{}) || r.MaxRuns<1 || r.MaxRuns>MaxRuns { return fmt.Errorf("invalid recipe quantities or capacity") }
		if err:=checkRefs(r.Requires,tech,0);err!=nil { return err }
	}
	return nil
}

// Run executes delivery -> scripted technology availability -> production in
// input-list priority -> consumption. No partial result on invalid input.
// Bounds prove arithmetic within int64: per component, total available stock
// before losses is <= 10^9*(1+4096+365*64*1000), below 2.4e16.
func Run(in Input) (Result,error) {
	if err:=validate(in);err!=nil { return Result{},err }
	schedule:=make([]Stock,in.Days+1)
	for _,d:=range in.Deliveries { schedule[d.Day]=schedule[d.Day].add(d.Quantity) }
	result:=Result{EvidenceClass:"SYNTHETIC",Days:make([]Day,0,in.Days)}
	stock:=in.Initial
	for n:=1;n<=in.Days;n++ {
		d:=Day{Day:n,Opening:stock,Delivered:schedule[n],Demand:in.Demand,Production:make([]Production,0,len(in.Recipes)),Technologies:make([]string,0,len(in.Technologies))}
		stock=stock.add(d.Delivered)
		active:=map[string]bool{}
		for _,t:=range in.Technologies {
			// Validation proves all prerequisites unlock strictly earlier.
			if t.UnlockDay<=n { active[t.ID]=true; d.Technologies=append(d.Technologies,t.ID) }
		}
		for _,r:=range in.Recipes {
			p:=Production{ID:r.ID,Status:"TECH_LOCKED"}
			unlocked:=true
			for _,t:=range r.Requires { if !active[t] { unlocked=false;break } }
			if unlocked {
				runs:=r.MaxRuns
				available,needed:=stock.values(),r.Input.values()
				for i,v:=range needed {
					if v>0 && available[i]/v<runs { runs=available[i]/v }
				}
				p.Runs=runs
				switch { case runs==0:p.Status="RESOURCE_STARVED"; case runs<r.MaxRuns:p.Status="PARTIAL"; default:p.Status="FULL" }
				debit,credit:=r.Input.mul(runs),r.Output.mul(runs)
				stock=stock.sub(debit).add(credit)
				d.Inputs=d.Inputs.add(debit)
				d.Produced=d.Produced.add(credit)
			}
			d.Production=append(d.Production,p)
		}
		d.Consumed=stock.minimum(d.Demand)
		d.Unmet=d.Demand.sub(d.Consumed)
		stock=stock.sub(d.Consumed)
		d.Stock=stock
		if !nonnegative(stock) || d.Opening.add(d.Delivered).add(d.Produced)!=d.Stock.add(d.Inputs).add(d.Consumed) || d.Consumed.add(d.Unmet)!=d.Demand {
			return Result{},fmt.Errorf("daily ledger invariant violated")
		}
		result.Days=append(result.Days,d)
	}
	return result,nil
}
