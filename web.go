
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func summary(a Audit) map[string]any {
	items := []map[string]any{}
	for _, s := range a.Scored {
		items = append(items, map[string]any{
			"name":   s.ID + " · " + s.Title,
			"detail": fmt.Sprintf("%s · %d · %d copies", s.Format, s.Year, s.Copies),
			"value":  s.Risk,
		})
	}
	return map[string]any{
		"metrics": map[string]any{
			"recordCount": len(a.Scored), "meanRisk": a.MeanRisk,
			"atRisk": a.AtRisk, "completeness": a.Completeness, "totalSizeMb": a.TotalSizeMb,
		},
		"items": items, "warnings": a.Warnings,
	}
}
func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
func handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			writeJSON(w, 404, map[string]string{"error": "not found"})
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, pageHTML)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{"ok": true, "agente": "ara1352", "porta": 13520})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		a, _ := analyze(demoInput())
		writeJSON(w, 200, summary(a))
	})
	mux.HandleFunc("/api/audit", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, 405, map[string]string{"error": "POST only"})
			return
		}
		var in Input
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			writeJSON(w, 400, map[string]string{"error": "invalid JSON"})
			return
		}
		a, err := analyze(in)
		if err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, summary(a))
	})
	return mux
}
