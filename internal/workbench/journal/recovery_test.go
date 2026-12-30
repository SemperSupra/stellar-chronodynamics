package journal

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"os/exec"
 "syscall"
	"testing"

	"github.com/SemperSupra/stellar-chronodynamics/integrated"
	"github.com/SemperSupra/stellar-chronodynamics/internal/workbench/correction"
)

func TestRecovery(t *testing.T) {
 dir:=os.Getenv("R012_TEST_DIR")
 if dir=="" {dir=t.TempDir()}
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
	
 phase:=os.Getenv("R012_TEST_PHASE")
 if phase!=""{
  rows,e:=Replay(dir,s)
  if e!=nil || len(rows)<1 || len(rows)>2 {t.Fatal("invalid replay",e)}
  r.ID="second";r.ExpectedHead=rows[0].Head;r.Action="RESTORE"
  switch phase{
  case "before","after":
   _,err=apply(dir,s,r,func(d,n string,b []byte)error{
    if n=="HEAD" && phase=="before"{return syscall.Kill(os.Getpid(),syscall.SIGKILL)}
    if e:=publish(d,n,b);e!=nil{return e}
    if n=="HEAD"{return syscall.Kill(os.Getpid(),syscall.SIGKILL)}
    return nil
   })
   t.Fatal("writer survived",err)
  case "old","new":
   expected:=1;if phase=="new"{expected=2}
   if len(rows)!=expected || rows[0].Request.ID!="first" || (expected==2 && rows[1].Request!=r){t.Fatal("wrong committed state")}
   if _,e:=Apply(dir,s,r);e==nil{t.Fatal("stale lock ignored")}
  case "retry":
   got,e:=Apply(dir,s,r);if e!=nil || got.ActiveSHA256!=p.BaseSHA256{t.Fatal(e)}
   history,e:=Replay(dir,s);if e!=nil || len(history)!=2 || history[1]!=got{t.Fatal("retry mismatch")}
  default:t.Fatal("bad phase")
  }
  return
 }
 child:=func(d,stage string,kill bool){
  cmd:=exec.Command(os.Args[0],"-test.run=^TestRecovery$")
  cmd.Env=append(os.Environ(),"R012_TEST_DIR="+d,"R012_TEST_PHASE="+stage)
  out,e:=cmd.CombinedOutput()
  if kill{
   var exit *exec.ExitError
   if !errors.As(e,&exit)||exit.Sys().(syscall.WaitStatus).Signal()!=syscall.SIGKILL{t.Fatalf("expected kill %v %s",e,out)}
  }else if e!=nil{t.Fatalf("%s %v %s",stage,e,out)}
 }
 for stage,want:=range map[string]string{"before":"old","after":"new"}{
  d:=t.TempDir()
  if _,e:=Apply(d,s,r);e!=nil{t.Fatal(e)}
  child(d,stage,true);child(d,want,false)
  if e:=os.Remove(filepath.Join(d,".writer"));e!=nil{t.Fatal(e)}
  child(d,"retry",false)
  t.Log(stage,"verified fresh replay and single retry")
 }
 if _,e:=Apply(dir,s,r);e!=nil{t.Fatal(e)}
 if e:=os.Remove(filepath.Join(dir,"HEAD"));e!=nil{t.Fatal(e)}
 if _,e:=Replay(dir,s);e==nil{t.Fatal("lost HEAD accepted")}
 if _,e:=Apply(dir,s,r);e==nil{t.Fatal("lost HEAD overwritten")}
}
