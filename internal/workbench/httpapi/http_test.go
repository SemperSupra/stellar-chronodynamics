package httpapi

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestBoundaries(t *testing.T) {
	const host = "127.0.0.1:1234"
	raw := []byte(`[{"id":"steady","evidence_class":"SYNTHETIC","days":[{"day":1,"society":{"events":[]}}]},{"id":"disrupted","evidence_class":"SYNTHETIC","days":[{"day":1,"society":{"events":[{"day":1,"kind":"SHOCK","before":0,"after":60}]}}]}]`)
	h, err := New(raw, host)
	if err != nil {
		t.Fatal(err)
	}
	raw[0] = '?'
	if _, err := New(raw, host); err == nil {
		t.Fatal("invalid fixture")
	}
	for _, x := range []struct {
		method, path, authority, origin string
		want int
	}{
		{"GET", "/v1/histories", host, "", 200},
		{"GET", "/health", "other", "", 403},
		{"GET", "/health", host, "https://example.org", 403},
		{"DELETE", "/v1/histories", host, "", 405},
		{"GET", "/v1/events/steady", host, "", 400},
		{"GET", "/health?x=1", host, "", 400},
		{"GET", "/"+strings.Repeat("x", 512), host, "", 414},
		{"GET", "/missing", host, "", 404},
	} {
		req := httptest.NewRequest(x.method, "http://"+x.authority+x.path, nil)
		if x.origin != "" {
			req.Header.Set("Origin", x.origin)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != x.want {
			t.Errorf("%s %s: %d want %d", x.method, x.path, rec.Code, x.want)
		}
	}
}
