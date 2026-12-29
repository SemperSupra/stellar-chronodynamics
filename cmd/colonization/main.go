package main

import (
 "encoding/json"
 "flag"
 "fmt"
 "io"
 "os"
 "github.com/SemperSupra/stellar-chronodynamics/colonization"
)

func run() error {
 path := flag.String("input", "", "Path to a synthetic colonization scenario JSON")
 flag.Parse()
 if *path == "" { return fmt.Errorf("-input is required") }
 f, err := os.Open(*path); if err != nil { return err }; defer f.Close()
 dec := json.NewDecoder(io.LimitReader(f, 65537)); dec.DisallowUnknownFields()
 var s colonization.Scenario
 if err := dec.Decode(&s); err != nil { return fmt.Errorf("scenario: %w", err) }
 var extra any
 if err := dec.Decode(&extra); err != io.EOF { return fmt.Errorf("scenario must contain exactly one JSON object") }
 r,err := colonization.Simulate(s); if err != nil { return err }
 out := struct {
   Schema string `json:"schema"`
   EvidenceClass string `json:"evidence_class"`
   Result colonization.Result `json:"result"`
   Stories []colonization.Story `json:"stories"`
 }{"stellar-chronodynamics.colonization.v0", "SYNTHETIC", r, colonization.Sift(r)}
 enc := json.NewEncoder(os.Stdout); enc.SetIndent("", "  ")
 return enc.Encode(out)
}
func main(){ if err := run(); err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) } }
