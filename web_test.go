
package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthAndDemo(t *testing.T) {
	h := handler()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"agente":"ara1352"`) || !strings.Contains(rec.Body.String(), `"porta":13520`) {
		t.Fatalf("health %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"meanRisk":45`) {
		t.Fatalf("demo %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/audit", strings.NewReader(`{"records":[{"id":"X1","title":"T","year":2020,"format":"mp4","sizeMb":10,"checksum":true,"copies":2}]}`)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"recordCount":1`) {
		t.Fatalf("audit %d %s", rec.Code, rec.Body.String())
	}
	var _ = http.MethodGet
}
