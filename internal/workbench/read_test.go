package workbench

import (
	"bytes"
	"encoding/json"
	"os/exec"
	"testing"
)

func TestInspection(t *testing.T) {
	const digest = "85097aed97618bf5d2277720d614682649448a2e7ed42ddd05b1ba93acb87589"
	raw, err := exec.Command("go", "run", "../../cmd/dossier-history", "../../fixtures/integrated-timely.json").Output()
	if err != nil {
		t.Fatal(err)
	}
	got := InspectPinned(raw, digest, "disrupted")
	if got.Error != nil || len(got.EvidenceIDs) != 8 || got.SourceSHA256 != digest {
		t.Fatalf("unexpected fixture: %+v %+v", got, got.Error)
	}
	a, err := json.Marshal(got)
	b, err2 := json.Marshal(Inspect(raw, "disrupted"))
	if err != nil || err2 != nil || !bytes.Equal(a, b) {
		t.Fatal("unstable envelope")
	}
	for _, id := range append([]string{"", "steady"}, got.EvidenceIDs...) {
		r := Inspect(raw, id)
		if r.Error != nil || r.Result == nil {
			t.Fatalf("lookup failed: %s", id)
		}
	}
	oracle := exec.Command("python3", "-c", `import sys,json,hashlib
raw=sys.stdin.buffer.read()
h=next(x for x in json.loads(raw) if x['id']=='disrupted')
print(json.dumps(['histories.json:sha256:%s:disrupted:%d:%d'%(hashlib.sha256(raw).hexdigest(),d['day'],i) for d in h['days'] for i,e in enumerate(d['society']['events'])],separators=(',',':')))`)
	oracle.Stdin = bytes.NewReader(raw)
	want, err := oracle.Output()
	ids, _ := json.Marshal(got.EvidenceIDs)
	if err != nil || !bytes.Equal(bytes.TrimSpace(want), ids) {
		t.Fatal("independent Python enumeration mismatch", err)
	}
	dup := bytes.Replace(raw, []byte(`"steady"`), []byte(`"disrupted"`), 1)
	for code, r := range map[string]Envelope{
		"INVALID_INPUT": InspectPinned(raw, "", ""),
		"STALE_REVISION": InspectPinned(append(raw, ' '), digest, ""),
		"VALIDATION_FAILED": Inspect(dup, ""),
		"LIMIT_EXCEEDED": Inspect(make([]byte, MaxHistory+1), ""),
		"NOT_FOUND": Inspect(raw, "missing"),
	} {
		if r.Error == nil || r.Error.Code != code || r.Result != nil || len(r.EvidenceIDs) != 0 {
			t.Fatalf("expected atomic failure %s", code)
		}
	}
}
