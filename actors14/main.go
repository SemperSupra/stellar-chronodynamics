// Experimental stdio adapter for the pinned R014 synthetic author fixtures.
package main

import (
 "context"
 "crypto/sha256"
 "encoding/json"
 "fmt"
 "io"
 "os"
 "os/exec"
 "path/filepath"
 "time"
 "strconv"
 "strings"

 "github.com/modelcontextprotocol/go-sdk/mcp"
)

type Register struct {
 ID string `json:"id"`
 Site string `json:"site"`
 Founding string `json:"source_event"`
}
type Catalog struct {
 Records []Register `json:"records"`
 Ledger string `json:"ledger_sha256"`
}
type Query struct {
 ID string `json:"id" jsonschema:"Exact register id from list_settlements"`
}
type ColonyQuery struct {
 ID string `json:"id" jsonschema:"Exact settlement register"`
 Route int `json:"route" jsonschema:"0 ridge crossing or 1 valley bypass"`
 Damage int `json:"damage" jsonschema:"Initial fictional damage 0 through 100"`
}
type ColonyResult struct {
 Scope ColonyQuery `json:"scope"`
 Model string `json:"model"`
 Grade string `json:"grade"`
 Days []map[string]int `json:"days"`
}
type Answer struct {
 Register Register `json:"register"`
 SiteJSON string `json:"site_json"`
 Grade string `json:"grade"`
}
func check(err error) {
 if err!=nil {fmt.Fprintln(os.Stderr, err); os.Exit(1)}
}
func require(ok bool, label string) {
 if !ok {check(fmt.Errorf("invalid %s",label))}
}
func read(root,name string) []byte {
 f,err:=os.Open(filepath.Join(root,name)); check(err); defer f.Close()
 b,err:=io.ReadAll(io.LimitReader(f,8388609)); check(err)
 require(len(b)<=8388608,name)
 return b
}
func main() {
 exe,err:=os.Executable(); check(err)
 root:=filepath.Dir(exe)
 raw:=read(root,"atlas.json")
 require(fmt.Sprintf("%x",sha256.Sum256(raw))=="4a5fad45a2899732a4eefc3a3272eaab26b000c4654db19e58f5841aaf3dfd68","atlas fixture")
 var cat Catalog
 var sites map[string]json.RawMessage
 check(json.Unmarshal(raw,&cat))
 check(json.Unmarshal(read(root,"sites.json"),&sites))
 require(len(cat.Records)==34 && len(sites)==34,"record count")
 rows:=map[string]Answer{}
 for _,r:=range cat.Records{
  b:=sites[r.ID]
  require(len(b)>0 && b[0]=='{',"site object")
  rows[r.ID]=Answer{r,string(b),"SYNTHETIC_SCENARIO"}
 }
 if len(os.Args)==2 && os.Args[1]=="-smoke" {smoke(exe,cat,rows);return}
 require(len(os.Args)==1,"arguments")
 srv:=mcp.NewServer(&mcp.Implementation{Name:"worldbuilding-offline",Version:"0.15.0"},nil)
 mcp.AddTool(srv,&mcp.Tool{Name:"list_settlements",Description:"List synthetic settlement registers, site names and founding event IDs for the author. Contains spoilers."},
  func(context.Context,*mcp.CallToolRequest,struct{})(*mcp.CallToolResult,Catalog,error){return nil,cat,nil})
 mcp.AddTool(srv,&mcp.Tool{Name:"inspect_site",Description:"Read one fictional site's model as JSON by exact register id. No approval or physical prediction."},
  func(_ context.Context,_ *mcp.CallToolRequest,q Query)(*mcp.CallToolResult,Answer,error){
   a,ok:=rows[q.ID]
   if !ok{return nil,Answer{},fmt.Errorf("unknown register")}
   return nil,a,nil
  })
 var projections map[string][]map[string][]map[string]int
 check(json.Unmarshal(read(root,"population.json"),&projections))
 model:=strings.TrimSpace(string(read(root,"model.txt")))
 require(len(model)==64 && len(projections)==34,"model")
 mcp.AddTool(srv,&mcp.Tool{Name:"inspect_colony",Description:"Five synthetic days of population, migration, production and stocks at one settlement. Route 0 ridge, 1 valley. Damage 0 to 100. No changes."},
  func(_ context.Context,_ *mcp.CallToolRequest,q ColonyQuery)(*mcp.CallToolResult,ColonyResult,error){
   v:=projections[q.ID]
   if len(v)!=2 || q.Route<0 || q.Route>1 || q.Damage<0 || q.Damage>100{return nil,ColonyResult{},fmt.Errorf("unknown register, route or damage")}
   days:=v[q.Route][strconv.Itoa(q.Damage)]
   if len(days)!=5{return nil,ColonyResult{},fmt.Errorf("incomplete projection")}
   return nil,ColonyResult{q,model,"SYNTHETIC",days},nil
  })
 check(srv.Run(context.Background(),&mcp.StdioTransport{}))
}
func smoke(exe string,cat Catalog,rows map[string]Answer){
 ctx,cancel:=context.WithTimeout(context.Background(),20*time.Second);defer cancel()
 cmd:=exec.CommandContext(ctx,exe);cmd.Stderr=os.Stderr
 client:=mcp.NewClient(&mcp.Implementation{Name:"fixture-client",Version:"1"},nil)
 session,err:=client.Connect(ctx,&mcp.CommandTransport{Command:cmd},nil);check(err)
 version:=session.InitializeResult().ProtocolVersion
 require(version!="","negotiation")
 tools,err:=session.ListTools(ctx,nil);check(err)
 require(len(tools.Tools)==3,"tool count")
 for _,t:=range tools.Tools{require(t.InputSchema!=nil && t.OutputSchema!=nil && t.Description!="","schema")}
 call:=func(name string,args any,v any){
  r,e:=session.CallTool(ctx,&mcp.CallToolParams{Name:name,Arguments:args})
  if v==nil{require(e!=nil || r.IsError,"negative case");return}
  check(e);require(!r.IsError,"tool result")
  b,e:=json.Marshal(r.StructuredContent);check(e);check(json.Unmarshal(b,v))
 }
 var got Catalog
 call("list_settlements",struct{}{},&got)
 require(len(got.Records)==34 && got.Ledger==cat.Ledger,"catalog")
 for i,r:=range got.Records{
  var a Answer
  call("inspect_site",Query{r.ID},&a)
  require(r==cat.Records[i] && a==rows[r.ID],"site parity")
 }
 call("inspect_site",Query{"unknown"},nil)
 call("inspect_site",map[string]int{"id":42},nil)
 call("inspect_site",map[string]string{},nil)
 call("inspect_site",Query{string(make([]byte,8192))},nil)
 call("unsupported",struct{}{},nil)
 check(session.Close())
 require(cmd.ProcessState!=nil && cmd.ProcessState.Success(),"clean EOF")
 fmt.Println("PASS MCP stdio",version,"3 tools, 34 exact site projections, 5 refusals, clean EOF")
}
