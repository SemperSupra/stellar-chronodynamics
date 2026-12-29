// Generate a read-only comparison for the pinned public demonstration.
package main
import (
 "os"
 "encoding/json"
 "github.com/SemperSupra/stellar-chronodynamics/integrated"
 "github.com/SemperSupra/stellar-chronodynamics/internal/workbench/correction"
)
func main(){
 data,err:=os.ReadFile("fixtures/integrated-timely.json")
 if err!=nil{panic(err)}
 var s integrated.Scenario
 if err=json.Unmarshal(data,&s);err!=nil{panic(err)}
 r,err:=correction.Preview(s,correction.Request{BaseSHA256:"85097aed97618bf5d2277720d614682649448a2e7ed42ddd05b1ba93acb87589",ScenarioID:s.ID,HistoryID:"disrupted",Parameter:correction.Parameter,Old:60,New:40,Reason:"Synthetic sensitivity check"})
 if err!=nil{panic(err)}
 if err=os.WriteFile(os.Args[1],r.Candidate,0600);err!=nil{panic(err)}
 if err=json.NewEncoder(os.Stdout).Encode(r);err!=nil{panic(err)}
}
