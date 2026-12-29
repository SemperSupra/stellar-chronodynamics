package main

import (
	"bytes"
	"encoding/json"
	"flag"
 "errors"
 "github.com/SemperSupra/stellar-chronodynamics/internal/workbench"
	"fmt"
	"github.com/SemperSupra/stellar-chronodynamics/f3review"
	"github.com/SemperSupra/stellar-chronodynamics/f4review"
	"io"
	"os"
)

var limit=errors.New("size")
func read(path string, n int64) ([]byte, error) {
	f, e := os.Open(path)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	b, e := io.ReadAll(io.LimitReader(f, n+1))
	if int64(len(b)) > n {
		return nil, limit
	}
	return b, e
}
func fail(code string,n int) int {
 fmt.Fprintln(os.Stderr,code)
 return n
}
func ioFail(e error)int{if e==limit{return fail("LIMIT_EXCEEDED",2)};return fail("IO_ERROR",1)}
func run(args []string) int {
 enc:=json.NewEncoder(os.Stdout)
 if len(args)==1 && args[0]=="--help" {
 fmt.Println("worldbuilding inspect -history FILE [-id ID] | review -history FILE -input FILE | capabilities --json")
 return 0
 }
 if len(args)==2 && args[0]=="capabilities" && args[1]=="--json" {
 if enc.Encode(map[string]any{"schema_version":"v1","operations":[]string{"inspect","review"},"read_only":true})!=nil{return 1};return 0
 }
 if len(args)<1 || (args[0]!="inspect" && args[0]!="review"){return fail("INVALID_INPUT",2)}
 fs:=flag.NewFlagSet(args[0],flag.ContinueOnError)
 h:=fs.String("history","","history file")
 var id,input string
 if args[0]=="inspect"{fs.StringVar(&id,"id","","history, day or evidence ID")}else{fs.StringVar(&input,"input","","review file")}
 if fs.Parse(args[1:])!=nil || fs.NArg()!=0 || *h=="" || (args[0]=="review" && input==""){return fail("INVALID_INPUT",2)}
 raw,e:=read(*h,workbench.MaxHistory);if e!=nil{return ioFail(e)}
 if args[0]=="inspect"{
  v:=workbench.Inspect(raw,id)
  if enc.Encode(v)!=nil{return 1}
  if v.Error!=nil{if v.Error.Code=="NOT_FOUND"||v.Error.Code=="STALE_REVISION"{return 3};return 2}
  return 0
 }
 b,e:=read(input,1<<20);if e!=nil{return ioFail(e)}
 d:=json.NewDecoder(bytes.NewReader(b));d.DisallowUnknownFields()
 var in f3review.Input
 if d.Decode(&in)!=nil||d.Decode(new(any))!=io.EOF{return fail("INVALID_INPUT",2)}
 v,e:=f4review.Run(raw,in);if e!=nil{return fail("VALIDATION_FAILED",2)}
 if enc.Encode(v)!=nil{return 1};return 0
}
func main(){os.Exit(run(os.Args[1:]))}
