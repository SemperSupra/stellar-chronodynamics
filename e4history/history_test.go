package e4history
import("encoding/json";"os";"reflect";"testing")
func fixture(t *testing.T,name string)Input{
 t.Helper();b,err:=os.ReadFile("../fixtures/civilization-"+name+".json");if err!=nil{t.Fatal(err)}
 var in Input;if err=json.Unmarshal(b,&in);err!=nil{t.Fatal(err)};return in
}
func TestCounterfactual(t *testing.T){
 a:=fixture(t,"steady");b:=fixture(t,"disrupted")
 x,err:=Run(a);if err!=nil{t.Fatal(err)}
 y,err:=Run(b);if err!=nil{t.Fatal(err)}
 z,err:=Run(b);if err!=nil||!reflect.DeepEqual(y,z){t.Fatal("nondeterministic")}
 if len(x.Beats)==0||len(y.Beats)<=len(x.Beats)||y.EvidenceClass!="SYNTHETIC"{t.Fatal("bad story")}
 kinds:=map[string]bool{}
 for _,q:=range y.Beats{
  if q.StockIndex<0||q.StockIndex>=len(y.Stock.Days)||q.EcologyIndex<0||q.EcologyIndex>=len(y.Ecology.Days)||q.Day!=y.Stock.Days[q.StockIndex].Day||q.Day!=y.Ecology.Days[q.EcologyIndex].Day{t.Fatalf("invalid witness %+v",q)}
  kinds[q.Kind]=true
 }
 for _,k:=range []string{"RESOURCE_SHORTFALL","RESOURCE_DEMAND_MET","TRANSFER_TO_REFUGE","TRANSFER_TO_COLONY","REPAIR_BLOCKED","DAMAGE_REPAIRED","TECH_AVAILABLE"}{if !kinds[k]{t.Errorf("missing %s",k)}}
}
func TestRejectContradictoryOrMissingObservations(t *testing.T){
 in:=fixture(t,"steady");in.Ecology.Days[0].Shortfall[0]=1
 if _,e:=Run(in);e==nil{t.Fatal("accepted injected shortfall")}
 in=fixture(t,"steady");in.Ecology.Days=in.Ecology.Days[:4]
 if _,e:=Run(in);e==nil{t.Fatal("accepted incomplete schedule")}
 in=fixture(t,"steady");in.Ecology.Days[1].Day=1
 if _,e:=Run(in);e==nil{t.Fatal("accepted duplicate day")}
}
