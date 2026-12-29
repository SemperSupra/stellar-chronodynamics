package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"github.com/SemperSupra/stellar-chronodynamics/f3review"
	"github.com/SemperSupra/stellar-chronodynamics/f4review"
	"io"
	"os"
)

func read(path string, n int64) ([]byte, error) {
	f, e := os.Open(path)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	b, e := io.ReadAll(io.LimitReader(f, n+1))
	if int64(len(b)) > n {
		return nil, fmt.Errorf("size")
	}
	return b, e
}
func run() error {
	h := flag.String("history", "", "exact history JSON")
	p := flag.String("input", "", "operator review input")
	flag.Parse()
	if *h == "" || *p == "" || flag.NArg() != 0 {
		return fmt.Errorf("usage: -history FILE -input FILE")
	}
	raw, e := read(*h, 4<<20)
	if e != nil {
		return e
	}
	b, e := read(*p, 1<<20)
	if e != nil {
		return e
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	var in f3review.Input
	if e = d.Decode(&in); e != nil {
		return e
	}
	if d.Decode(new(any)) != io.EOF {
		return fmt.Errorf("trailing input")
	}
	r, e := f4review.Run(raw, in)
	if e != nil {
		return e
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(r)
}
func main() {
	if e := run(); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
