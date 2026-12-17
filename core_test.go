
package main

import (
	"os"
	"strings"
	"testing"
)

func TestDemoAudit(t *testing.T) {
	a, err := analyze(demoInput())
	if err != nil {
		t.Fatal(err)
	}
	if len(a.Scored) != 6 || a.MeanRisk != 45.0 || a.AtRisk != 3 {
		t.Fatalf("got n=%d mean=%.1f atRisk=%d", len(a.Scored), a.MeanRisk, a.AtRisk)
	}
	if a.Scored[0].ID != "VHS-1987" || a.Scored[0].Risk != 100 {
		t.Fatalf("worst first: %+v", a.Scored[0])
	}
	if a.Completeness != 96.7 {
		t.Fatalf("completeness %.1f", a.Completeness)
	}
}
func TestWarnings(t *testing.T) {
	a, _ := analyze(demoInput())
	joined := strings.Join(a.Warnings, ",")
	for _, code := range []string{"single_copy", "missing_checksum", "obsolete_format"} {
		if !strings.Contains(joined, code) {
			t.Fatalf("missing warning %s in %s", code, joined)
		}
	}
}
func TestRejectsEmpty(t *testing.T) {
	if _, err := analyze(Input{}); err == nil {
		t.Fatal("expected error")
	}
}
func TestChartDeterministic(t *testing.T) {
	a, _ := analyze(demoInput())
	if chartSVG(a) != chartSVG(a) || !strings.Contains(chartSVG(a), "VHS-1987") {
		t.Fatal("chart not deterministic")
	}
}
func TestPageTrilingual(t *testing.T) {
	for _, lang := range []string{"en", "pt", "es"} {
		if !strings.Contains(pageHTML, `data-lang="`+lang+`"`) {
			t.Fatalf("selector %s", lang)
		}
	}
	if !strings.Contains(pageHTML, `localStorage.getItem("ara1352-lang") || "en"`) {
		t.Fatal("EN default + localStorage")
	}
	for _, key := range []string{`"heroLabel":`, `"subtitle":`, `"run":`, `"m_meanRisk":`, `"w_single_copy":`, `"footer":`} {
		if strings.Count(pageHTML, key) != 3 {
			t.Fatalf("key %s count %d", key, strings.Count(pageHTML, key))
		}
	}
}
func TestReadmes(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("missing %s", f)
		}
		s := string(b)
		if !strings.Contains(s, "README.pt-BR.md") || !strings.Contains(s, "README.es.md") || !strings.Contains(s, "assets/demo.gif") {
			t.Fatalf("links in %s", f)
		}
	}
}
