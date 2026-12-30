// Synthetic demonstration only. Uses the pinned scenario adjacent to this binary.
package main

import (
 "encoding/json"
 "flag"
 "fmt"
 "os"
 "path/filepath"

 "github.com/SemperSupra/stellar-chronodynamics/integrated"
 "github.com/SemperSupra/stellar-chronodynamics/internal/workbench/correction"
 "github.com/SemperSupra/stellar-chronodynamics/internal/workbench/journal"
)

func run() error {
 dir:=flag.String("dir","","existing private test directory")
 action:=flag.String("action","SHOW","SHOW, PREVIEW, APPROVE, RESTORE or REJECT")
 id:=flag.String("id","","unique request ID")
 head:=flag.String("head","","expected journal head")
 reason:=flag.String("reason","","synthetic reason")
 damage:=flag.Int64("damage",40,"synthetic initial damage")
 confirm:=flag.Bool("confirm-synthetic",false,"confirm a synthetic decision")
 flag.Parse()
 if flag.NArg()!=0 || *dir=="" {return fmt.Errorf("specify -dir")}
 exe,err:=os.Executable();if err!=nil{return err}
 raw,err:=os.ReadFile(filepath.Join(filepath.Dir(exe),"integrated-timely.json"));if err!=nil{return err}
 var s integrated.Scenario
 if err=json.Unmarshal(raw,&s);err!=nil{return err}
 rows,err:=journal.Replay(*dir,s);if err!=nil{return err}
 out:=json.NewEncoder(os.Stdout)
 if *action=="SHOW"{return out.Encode(rows)}
 req:=correction.Request{BaseSHA256:"85097aed97618bf5d2277720d614682649448a2e7ed42ddd05b1ba93acb87589",ScenarioID:s.ID,HistoryID:"disrupted",Parameter:correction.Parameter,Old:60,New:*damage,Reason:*reason}
 p,err:=correction.Preview(s,req);if err!=nil{return err}
 if *action=="PREVIEW"{return out.Encode(p)}
 receipt,err:=journal.Apply(*dir,s,journal.Request{ID:*id,ExpectedHead:*head,Mode:journal.Mode,Action:*action,Reason:*reason,CandidateSHA256:p.CandidateSHA256,Confirm:*confirm,Proposal:req})
 if err!=nil{return err}
 return out.Encode(receipt)
}
func main(){if err:=run();err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}}
