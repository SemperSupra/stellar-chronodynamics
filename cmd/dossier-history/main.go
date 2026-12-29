package main

import (
 "encoding/json"
 "fmt"
 "os"

 "github.com/SemperSupra/stellar-chronodynamics/integrated"
 "github.com/SemperSupra/stellar-chronodynamics/internal/dossierhistory"
)

func main(){

 if len(os.Args)!=2{fmt.Fprintln(os.Stderr,"usage: dossier-history FOUNDING_JSON");os.Exit(2)}
 raw,err:=os.ReadFile(os.Args[1]);if err!=nil{panic(err)}
 var s integrated.Scenario;if err=json.Unmarshal(raw,&s);err!=nil{panic(err)}

 data,err:=dossierhistory.Generate(s,60);if err!=nil{panic(err)}
 if _,err=os.Stdout.Write(data);err!=nil{panic(err)}
}
