package main

import (
 "bytes"
 "encoding/json"
 "flag"
 "fmt"
 "io"
 "os"
 "github.com/SemperSupra/stellar-chronodynamics/e4history"
)
func run(args []string,w io.Writer)error{
 f:=flag.NewFlagSet("civilization",flag.ContinueOnError);f.SetOutput(io.Discard)
 path:=f.String("input","","synthetic civilization JSON input (required)")
 if err:=f.Parse(args);err!=nil{return err}
 if *path==""||f.NArg()!=0{return fmt.Errorf("usage: civilization -input FILE")}
 file,err:=os.Open(*path);if err!=nil{return err};defer file.Close()
 raw,err:=io.ReadAll(io.LimitReader(file,65537));if err!=nil{return err}
 if len(raw)>65536||len(bytes.TrimSpace(raw))==0||bytes.Equal(bytes.TrimSpace(raw),[]byte("null")){return fmt.Errorf("invalid input size/value")}
 dec:=json.NewDecoder(bytes.NewReader(raw));dec.DisallowUnknownFields()
 var in e4history.Input
 if err:=dec.Decode(&in);err!=nil{return err}
 if err:=dec.Decode(new(any));err!=io.EOF{return fmt.Errorf("trailing input")}
 out,err:=e4history.Run(in);if err!=nil{return err}
 enc:=json.NewEncoder(w);enc.SetIndent("","  ");return enc.Encode(out)
}
func main(){if err:=run(os.Args[1:],os.Stdout);err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}}
