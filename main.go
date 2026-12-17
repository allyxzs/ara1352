
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

const version = "1.0.0"

func show(a Audit, lang string) {
	title := "ARA 1352 — Dance Archive (demo, 2026-12-17)"
	if lang == "pt" {
		title = "ARA 1352 — Arquivo de Dança (demo, 2026-12-17)"
	} else if lang == "es" {
		title = "ARA 1352 — Archivo de Danza (demo, 2026-12-17)"
	}
	fmt.Println(title)
	for _, s := range a.Scored {
		fmt.Printf("- %-9s %-28s %s %d copies=%d risk=%.0f\n", s.ID, s.Title, s.Format, s.Year, s.Copies, s.Risk)
	}
	fmt.Printf("%d records · mean risk %.1f · %d at risk · metadata %.1f%%\n",
		len(a.Scored), a.MeanRisk, a.AtRisk, a.Completeness)
	for _, wcode := range a.Warnings {
		fmt.Println("warning:", wcode)
	}
}
func main() {
	args := os.Args[1:]
	lang := "en"
	jsonOut := false
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) {
			lang = args[i+1]
		}
		if a == "--json" {
			jsonOut = true
		}
	}
	cmd := "help"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1352", version)
	case "demo":
		a, _ := analyze(demoInput())
		if jsonOut {
			_ = json.NewEncoder(os.Stdout).Encode(summary(a))
		} else {
			show(a, lang)
		}
	case "audit":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: audit exemplo/registros.json")
			os.Exit(2)
		}
		data, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		var in Input
		if err := json.Unmarshal(data, &in); err != nil {
			fmt.Fprintln(os.Stderr, "invalid JSON:", err)
			os.Exit(2)
		}
		a, err := analyze(in)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(2)
		}
		if jsonOut {
			_ = json.NewEncoder(os.Stdout).Encode(summary(a))
		} else {
			show(a, lang)
		}
	case "grafico":
		a, _ := analyze(demoInput())
		svg := chartSVG(a)
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(svg), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(2)
			}
		} else {
			fmt.Print(svg)
		}
	case "serve":
		fmt.Println("ARA 1352 Dance Archive at http://127.0.0.1:13520")
		if err := http.ListenAndServe("127.0.0.1:13520", handler()); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Printf("ARA 1352 Dance Archive %s\nUsage:\n  ./bin/ara1352 demo [--json] [--lang en|pt|es]\n  ./bin/ara1352 audit exemplo/registros.json [--json]\n  ./bin/ara1352 grafico [out.svg]\n  ./bin/ara1352 serve   # http://127.0.0.1:13520\n  ./bin/ara1352 --version\n", version)
	}
}
