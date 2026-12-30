// Command workbench-cases exports the bounded synthetic comparison library.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"strconv"

	"github.com/SemperSupra/stellar-chronodynamics/integrated"
	"github.com/SemperSupra/stellar-chronodynamics/internal/dossierhistory"
	"github.com/SemperSupra/stellar-chronodynamics/internal/workbench/correction"
)

const source = "85097aed97618bf5d2277720d614682649448a2e7ed42ddd05b1ba93acb87589"

func main() {
	data, err := os.ReadFile("fixtures/integrated-timely.json")
	if err != nil {
		panic(err)
	}
	var scenario integrated.Scenario
	if err := json.Unmarshal(data, &scenario); err != nil {
		panic(err)
	}
	base, err := dossierhistory.Generate(scenario, 60)
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(base)) != source {
		panic("baseline mismatch")
	}
	var reference []dossierhistory.History
	if err := json.Unmarshal(base, &reference); err != nil || len(reference) != 2 {
		panic("bad history pair")
	}
	cases := make(map[string]json.RawMessage, 101)
	for shock := int64(0); shock <= 100; shock++ {
		raw, err := dossierhistory.Generate(scenario, shock)
		if err != nil {
			panic(err)
		}
		if shock == 60 {
			if !bytes.Equal(raw, base) {
				panic("nondeterministic baseline")
			}
		} else {
			p, err := correction.Preview(scenario, correction.Request{
				BaseSHA256: source, ScenarioID: scenario.ID, HistoryID: "disrupted",
				Parameter: correction.Parameter, Old: 60, New: shock, Reason: "Synthetic sensitivity check",
			})
			if err != nil || !bytes.Equal(raw, p.Candidate) || p.CandidateSHA256 != fmt.Sprintf("%x", sha256.Sum256(raw)) {
				panic(fmt.Sprintf("preview mismatch at %d", shock))
			}
		}
		var pair []json.RawMessage
		var h dossierhistory.History
		var baseline []json.RawMessage
		if json.Unmarshal(base, &baseline) != nil || json.Unmarshal(raw, &pair) != nil || len(pair) != 2 ||
			!bytes.Equal(pair[0], baseline[0]) || json.Unmarshal(pair[1], &h) != nil ||
			h.ID != "disrupted" || len(h.Days) != len(reference[1].Days) {
			panic(fmt.Sprintf("history mismatch at %d", shock))
		}
		for i, day := range h.Days {
			old := reference[1].Days[i]
			if day.Day != old.Day || !reflect.DeepEqual(day.Resources, old.Resources) {
				panic(fmt.Sprintf("resource mismatch at %d day %d", shock, day.Day))
			}
		}
		cases[strconv.FormatInt(shock, 10)] = pair[1]
	}
	if err := json.NewEncoder(os.Stdout).Encode(cases); err != nil {
		panic(err)
	}
}
