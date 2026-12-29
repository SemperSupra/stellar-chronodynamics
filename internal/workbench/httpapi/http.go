// Package httpapi serves an immutable synthetic fixture to loopback clients.
package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/SemperSupra/stellar-chronodynamics/internal/workbench"
)

func New(raw []byte, host string) (http.Handler, error) {
	data := append([]byte(nil), raw...)
	all := workbench.Inspect(data, "")
	if all.Error != nil {
		return nil, errors.New(all.Error.Code)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		reply := func(status int, v any) {
			w.WriteHeader(status)
			_ = json.NewEncoder(w).Encode(v)
		}
		fail := func(status int, code string) {
			reply(status, workbench.Envelope{
				SchemaVersion: "v1", Operation: "inspect", Status: "ERROR",
				EvidenceIDs: []string{}, Limitations: []string{"Read-only synthetic fixture."},
				Error: &workbench.Failure{Code: code},
			})
		}
		if r.Host != host || len(r.Header.Values("Origin")) != 0 {
			fail(403, "UNSUPPORTED")
			return
		}
		if r.Method != "GET" {
			w.Header().Set("Allow", "GET")
			fail(405, "UNSUPPORTED")
			return
		}
		if len(r.URL.RequestURI()) > 512 {
			fail(414, "LIMIT_EXCEEDED")
			return
		}
		if r.ContentLength != 0 || len(r.TransferEncoding) > 0 {
			fail(413, "LIMIT_EXCEEDED")
			return
		}
		if r.URL.RawQuery != "" || r.URL.ForceQuery {
			fail(400, "INVALID_INPUT")
			return
		}
		switch r.URL.Path {
		case "/health":
			reply(200, map[string]string{"status": "OK"})
		case "/v1/capabilities":
			reply(200, map[string]any{"schema_version": "v1", "operations": []string{"inspect"}, "read_only": true})
		case "/v1/histories":
			reply(200, all)
		default:
			const prefix = "/v1/events/"
			if !strings.HasPrefix(r.URL.Path, prefix) {
				fail(404, "NOT_FOUND")
				return
			}
			id := strings.TrimPrefix(r.URL.Path, prefix)
			if !strings.HasPrefix(id, "histories.json:sha256:") || strings.Contains(id, "/") {
				fail(400, "INVALID_INPUT")
				return
			}
			item := workbench.Inspect(data, id)
			status := 200
			if item.Error != nil {
				status = 404
				if item.Error.Code == "STALE_REVISION" {
					status = 409
				}
			}
			reply(status, item)
		}
	}), nil
}
