package main

import (
	"encoding/json"
	"flag"
	"fmt"
	d "github.com/SemperSupra/stellar-chronodynamics/d2dynamics"
	"io"
	"os"
)

func run() error {
	path := flag.String("input", "", "bounded source input JSON")
	flag.Parse()
	if *path == "" || flag.NArg() != 0 {
		return fmt.Errorf("usage: -input FILE")
	}
	f, e := os.Open(*path)
	if e != nil {
		return e
	}
	defer f.Close()
	dec := json.NewDecoder(io.LimitReader(f, 1<<20))
	dec.DisallowUnknownFields()
	var in d.Input
	if e = dec.Decode(&in); e != nil {
		return e
	}
	if dec.Decode(new(any)) != io.EOF {
		return fmt.Errorf("trailing input")
	}
	out, e := d.Evaluate(in)
	if e != nil {
		return e
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}
func main() {
	if e := run(); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
