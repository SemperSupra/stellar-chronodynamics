// Command stellartrack screens bounded caller-supplied time-series fixtures.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/SemperSupra/stellar-chronodynamics/stellartrack"
)
const maxInput = 1<<20
func execute(path string) error {
	f,err := os.Open(path)
	if err != nil {return err}
	defer f.Close()
	data,err := io.ReadAll(io.LimitReader(f,maxInput+1))
	if err != nil {return err}
	if len(data)>maxInput {return errors.New("input exceeds 1 MiB")}
	var in *stellartrack.Input
	d:=json.NewDecoder(bytes.NewReader(data));d.DisallowUnknownFields()
	if err:=d.Decode(&in);err!=nil {return err}
	if in==nil{return errors.New("null input")}
	var trailing any
	if err:=d.Decode(&trailing);err!=io.EOF{return errors.New("trailing input")}
	result,err:=stellartrack.Run(*in)
	if err!=nil{return err}
	enc:=json.NewEncoder(os.Stdout);enc.SetIndent("","  ")
	return enc.Encode(result)
}
func main(){
	path:=flag.String("input","","JSON track input path");flag.Parse()
	if *path==""||flag.NArg()!=0{fmt.Fprintln(os.Stderr,"require -input path, no positional arguments");os.Exit(2)}
	if err:=execute(*path);err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}
}
