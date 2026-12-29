package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/SemperSupra/stellar-chronodynamics/hz"
)

const maxInputBytes = 65536
const maxSnapshots = 10

func run() error {
	path := flag.String("input", "", "Path to a synthetic reference-case array JSON")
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
	var inputs []*hz.Input
	if err := dec.Decode(&inputs); err != nil {
		return fmt.Errorf("snapshot array: %w", err)
	}
	if len(inputs) < 1 || len(inputs) > maxSnapshots {
		return fmt.Errorf("snapshot array must contain 1..%d objects", maxSnapshots)
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return fmt.Errorf("input must contain exactly one JSON array")
	}
	results := make([]hz.Result, 0, len(inputs))
	seen := make(map[string]bool)
	for _, in := range inputs {
		if in == nil {
			return fmt.Errorf("snapshot must be a non-null JSON object")
		}
		if seen[in.ID] {
			return fmt.Errorf("duplicate snapshot id: %q", in.ID)
		}
		seen[in.ID] = true
		r, err := hz.Evaluate(*in)
		if err != nil {
			return fmt.Errorf("snapshot %q: %w", in.ID, err)
		}
		results = append(results, r)
	}
	out := struct {
		Schema        string      `json:"schema"`
		EvidenceClass string      `json:"evidence_class"`
		Results       []hz.Result `json:"results"`
	}{
		Schema: "stellar-chronodynamics.hz-reference.v0",
		EvidenceClass: "INFERRED_REFERENCE_FROM_SYNTHETIC_INPUT",
		Results: results,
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
