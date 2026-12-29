package journal

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/SemperSupra/stellar-chronodynamics/integrated"
	"github.com/SemperSupra/stellar-chronodynamics/internal/workbench/correction"
)

func TestSyntheticJournal(t *testing.T) {
	dir := t.TempDir()
	data, err := os.ReadFile("../../../fixtures/integrated-timely.json")
	var s integrated.Scenario
	if err != nil || json.Unmarshal(data, &s) != nil {
		t.Fatal("fixture")
	}
	p := correction.Request{BaseSHA256:"85097aed97618bf5d2277720d614682649448a2e7ed42ddd05b1ba93acb87589",
		ScenarioID:s.ID, HistoryID:"disrupted", Parameter:correction.Parameter, Old:60, New:40, Reason:"fixture"}
	c, err := correction.Preview(s,p)
	if err != nil { t.Fatal(err) }
	r := Request{ID:"first", Mode:Mode, Action:"APPROVE", Reason:"synthetic preference for this branch", Confirm:true, CandidateSHA256:c.CandidateSHA256, Proposal:p}
	a, err := Apply(dir,s,r)
	if err != nil || a.ActiveSHA256 != c.CandidateSHA256 { t.Fatal(err) }
	if b, err := Apply(dir,s,r); err != nil || a != b { t.Fatal("duplicate") }
	if rows,err := Replay(t.TempDir(),s); err != nil || len(rows)!=0 { t.Fatal("scope leaked") }
	conflict := r
	conflict.Reason = "changed"
	if _,err := Apply(dir,s,conflict); err == nil { t.Fatal("ID reuse") }
	r.ExpectedHead, r.ID, r.Action = a.Head, "second", "RESTORE"
	for _, mutate := range []func(*Request){
		func(x *Request){x.Confirm=false},
		func(x *Request){x.Mode="AGENT"},
		func(x *Request){x.ExpectedHead="stale"},
		func(x *Request){x.CandidateSHA256="bad"},
	} {
		bad := r
		mutate(&bad)
		if _,err := Apply(dir,s,bad); err == nil { t.Fatal("accepted invalid request") }
	}
	if _,err := apply(dir,s,r,func(d,n string,b []byte)error{
		if n=="HEAD" {return errors.New("interrupted before pointer publication")}
		return publish(d,n,b)
	}); err == nil { t.Fatal("missing interruption") }
	if rows,err := Replay(dir,s); err != nil || len(rows)!=1 || rows[0]!=a {t.Fatal("partial publication")}
	b,err := Apply(dir,s,r)
	if err != nil || b.ActiveSHA256 != p.BaseSHA256 {t.Fatal("restore",err)}
	for i:=0;i<2;i++ {
		rows,err:=Replay(dir,s)
		if err!=nil || !reflect.DeepEqual(rows,[]Receipt{a,b}) { t.Fatal("cold replay",err) }
	}
	reject:=r
 reject.ID,reject.ExpectedHead,reject.Action="third",b.Head,"REJECT"
 rejected,err:=Apply(dir,s,reject)
 if err!=nil || rejected.ActiveSHA256!=p.BaseSHA256 { t.Fatal("reject changed selection",err) }
 if rows,err:=Replay(dir,s);err!=nil || !reflect.DeepEqual(rows,[]Receipt{a,b,rejected}){t.Fatal("rejection missing on replay",err)}
 if err:=os.Mkdir(filepath.Join(dir,".writer"),0700); err!=nil {t.Fatal(err)}
	if _,err:=Apply(dir,s,r);err==nil {t.Fatal("concurrent writer")}
	if err:=os.WriteFile(filepath.Join(dir,a.Head),[]byte("corrupted"),0600);err!=nil {t.Fatal(err)}
	if _,err:=Replay(dir,s);err==nil {t.Fatal("corrupt ancestor")}
}
