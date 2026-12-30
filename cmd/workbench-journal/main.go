// Command workbench-journal reviews a single synthetic proposal from an offline export.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
 "encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/SemperSupra/stellar-chronodynamics/integrated"
	"github.com/SemperSupra/stellar-chronodynamics/internal/workbench/correction"
	"github.com/SemperSupra/stellar-chronodynamics/internal/workbench/journal"
)

const source = "85097aed97618bf5d2277720d614682649448a2e7ed42ddd05b1ba93acb87589"

type note struct {
	ID string `json:"id"`
	Founding string `json:"founding"`
	Day int `json:"day"`
	Route *int `json:"route"`
 Damage *int64 `json:"damage"`
	Choice string `json:"choice"`
	Reason string `json:"reason"`
}

type packet struct {
	Model string `json:"model"`
 Schema string `json:"schema"`
	Ledger string `json:"ledger"`
	Source string `json:"source"`
	Notes []note `json:"notes"`
}

type atlas struct {
	Ledger string `json:"ledger_sha256"`
	Records []struct {
		ID string `json:"id"`
		Founding string `json:"source_event"`
	} `json:"records"`
}

func digest(b []byte) string { return fmt.Sprintf("%x",sha256.Sum256(b)) }

func pinned(dir, name, sum string, target any) error {
	b, err := os.ReadFile(filepath.Join(dir,name))
	if err != nil || digest(b) != sum { return errors.New("missing or stale fixture: "+name) }
	return json.Unmarshal(b,target)
}

// Reject duplicate, ambiguous (case-insensitive) and misplaced fields.
func shape(d *json.Decoder, depth int) error {
	t, err := d.Token()
	if err != nil {return err}
	bad := errors.New("invalid JSON shape")
	switch t {
	case json.Delim('{'):
		if depth != 0 && depth != 2 {return bad}
		allowed := " schema model ledger source notes "
		if depth == 2 {allowed=" id founding day damage route choice reason "}
		seen:=map[string]bool{}
		for d.More() {
			k,err:=d.Token()
			key,ok:=k.(string)
			if err!=nil || !ok || seen[key] || strings.Contains(key," ") || !strings.Contains(allowed," "+key+" "){return bad}
			seen[key]=true
			if err:=shape(d,depth+1);err!=nil{return err}
		}
		if len(seen)!=len(strings.Fields(allowed)){return bad}
	case json.Delim('['):
		if depth!=1{return bad}
		for d.More(){if err:=shape(d,2);err!=nil{return err}}
	default:
		if t==nil || (depth!=1 && depth!=3){return bad}
		return nil
	}
	_,err=d.Token()
	return err
}

func load(path string, model string, ledger string, refs map[string]string, i int) (note,error) {
	f,err:=os.Open(path)
	if err!=nil{return note{},err}
	defer f.Close()
	raw,err:=io.ReadAll(io.LimitReader(f,524289))
	var p packet
	if err!=nil || len(raw)>524288 || !utf8.Valid(raw) || shape(json.NewDecoder(bytes.NewReader(raw)),0)!=nil ||
		json.Unmarshal(raw,&p)!=nil || p.Schema!="wb15" || p.Model!=model || p.Source!=source || p.Ledger!=ledger ||
		i<0 || i>=len(p.Notes) || len(p.Notes)>100 {return note{},errors.New("invalid export, stale reference or index")}
	for _,n:=range p.Notes {
		if n.Founding=="" || refs[n.ID]!=n.Founding || n.Day<10 || n.Day>14 || n.Damage==nil || n.Route==nil || *n.Route<0 || *n.Route>1 ||
			*n.Damage<0 || *n.Damage>100 || (n.Choice!="Propose" && n.Choice!="Question" && n.Choice!="Reject") ||
			strings.TrimSpace(n.Reason)=="" || len(utf16.Encode([]rune(n.Reason)))>800 {
			return note{},errors.New("invalid note")
		}
	}
	return p.Notes[i],nil
}

func run() error {
	root:=flag.String("dir","","existing private test root for synthetic register journals")
	reg:=flag.String("register","","Atlas register ID")
	path:=flag.String("input","","wb15 export JSON (five-day reference)")
	index:=flag.Int("index",0,"zero-based note index")
	action:=flag.String("action","PREVIEW","PREVIEW, APPROVE, RESTORE or SHOW")
	confirm:=flag.String("confirm","","explicit synthetic confirmation token from matching preview")
	flag.Parse()
	if flag.NArg()!=0 || *root=="" || *reg=="" {return errors.New("specify -dir and -register")}
	exe,err:=os.Executable()
	if err!=nil{return err}
	rawModel, err:=os.ReadFile(filepath.Join(filepath.Dir(exe),"model.txt"))
 if err!=nil{return errors.New("missing model revision")}
 model:=strings.TrimSuffix(string(rawModel),"\n")
 if model!="3b0b85c6c0195ae517e161948f9dd28172d628cf973aca007b0da19bb14e2e37"{return errors.New("unexpected model revision")}
 if _,e:=hex.DecodeString(model);e!=nil || len(model)!=64 || strings.ToLower(model)!=model{return errors.New("invalid model revision")}
 var a atlas
	var s integrated.Scenario
	if err=pinned(filepath.Dir(exe),"atlas.json","4a5fad45a2899732a4eefc3a3272eaab26b000c4654db19e58f5841aaf3dfd68",&a);err!=nil{return err}
	if err=pinned(filepath.Dir(exe),"integrated-timely.json","0d5b9ebe818b3ba78f2cb142647ed1d511319f95cbcda3e78df39f137714d814",&s);err!=nil{return err}
	refs:=map[string]string{}
	for _,r:=range a.Records {refs[r.ID]=r.Founding}
	if refs[*reg]=="" {return errors.New("unknown register")}
	fi,err:=os.Stat(*root)
	if err!=nil || !fi.IsDir(){return errors.New("existing test directory required")}
	dir:=filepath.Join(*root,*reg)
	var rows=[]journal.Receipt{}
	fi,err=os.Lstat(dir)
	fresh:=errors.Is(err,os.ErrNotExist)
	if !fresh {
		if err!=nil || !fi.IsDir(){return errors.New("invalid register directory")}
		rows,err=journal.Replay(dir,s)
		if err!=nil{return err}
	}
	head,active:="",source
	prefix:=*reg+"/"
	for _,r:=range rows {
		if !strings.HasPrefix(r.Request.ID,prefix)||!strings.HasSuffix(r.Request.Reason," model="+model){return errors.New("foreign register or stale model")}
		head,active=r.Head,r.ActiveSHA256
	}
	out:=json.NewEncoder(os.Stdout)
	if *action=="SHOW" && *confirm=="" {return out.Encode(rows)}
	n,err:=load(*path,model,a.Ledger,refs,*index)
	if err!=nil{return err}
	if n.ID!=*reg || n.Choice!="Propose" || *n.Damage==60 {return errors.New("select a changed Propose note from this register")}
	if len(n.Reason)>1024{return errors.New("journal limit: 1024 UTF-8 bytes for selected reason")}
	op:=*action
	if op=="PREVIEW" && *confirm=="" {op="APPROVE"} else if op!="APPROVE" && op!="RESTORE" {return errors.New("unsupported action")}
	proposal:=correction.Request{BaseSHA256:source,ScenarioID:s.ID,HistoryID:"disrupted",Parameter:correction.Parameter,Old:60,New:*n.Damage,Reason:n.Reason}
	p,err:=correction.Preview(s,proposal)
	if err!=nil{return err}
	// The receipt binds the originating day and founding reference even when
	// multiple registers share the same underlying simulation.
	context:=fmt.Sprintf("%s day=%d founding=%s route=%d model=%s",n.ID,n.Day,n.Founding,*n.Route,model)
	if op=="RESTORE" && (len(rows)==0 || active!=p.CandidateSHA256 || rows[len(rows)-1].Request.Reason!=context || rows[len(rows)-1].Request.Proposal!=proposal) {
		return errors.New("restore requires the active proposal")
	}
	b,err:=json.Marshal([]any{"wb15",model,a.Ledger,n,head,op,p.CandidateSHA256,source})
	if err!=nil{return err}
	token:=digest(b)
	if *confirm=="" {
		if *action=="APPROVE"{return errors.New("preview first and confirm token")}
		return out.Encode(map[string]any{"operation":op,"model":model,"register":*reg,"note":n,"token":token,"head":head,"active_sha256":active,"candidate_sha256":p.CandidateSHA256,"base_sha256":source,"affected_days":p.AffectedDays,"mode":journal.Mode})
	}
	if *confirm!=token {return errors.New("stale or mismatched confirmation")}
	if fresh {if err:=os.Mkdir(dir,0700);err!=nil{return err}}
	row,err:=journal.Apply(dir,s,journal.Request{ID:prefix+token,ExpectedHead:head,Mode:journal.Mode,Action:op,Reason:context,CandidateSHA256:p.CandidateSHA256,Confirm:true,Proposal:proposal})
	if err!=nil{return err}
	return out.Encode(row)
}

func main(){
	if err:=run();err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}
}
