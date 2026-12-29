package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/SemperSupra/stellar-chronodynamics/settlement"
)

const maxInputBytes = 65536

func run() error {
	path := flag.String("input", "", "Path to a synthetic settlement scenario JSON")
	flag.Parse()
	if *path == "" || flag.NArg() != 0 {
		return fmt.Errorf("provide exactly one -input path and no positional arguments")
	}
	f, err := os.Open(*path)
	if err != nil {
		return err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxInputBytes+1))
	if err != nil {
		return err
	}
	if len(data) > maxInputBytes {
		return fmt.Errorf("input exceeds %d bytes", maxInputBytes)
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var s *settlement.Scenario
	if err := dec.Decode(&s); err != nil {
		return fmt.Errorf("scenario: %w", err)
	}
	if s == nil {
		return fmt.Errorf("scenario must be a non-null JSON object")
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return fmt.Errorf("scenario must contain exactly one JSON object")
	}
	r, err := settlement.Simulate(*s)
	if err != nil {
		return err
	}
	out := struct {
		Schema        string            `json:"schema"`
		EvidenceClass string            `json:"evidence_class"`
		Result        settlement.Result `json:"result"`
	}{
		Schema: "stellar-chronodynamics.settlement.v0",
		EvidenceClass: "SYNTHETIC",
		Result: r,
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
