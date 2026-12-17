
package main

import (
	"fmt"
	"sort"
	"strings"
)

type Record struct {
	ID       string  `json:"id"`
	Title    string  `json:"title"`
	Year     int     `json:"year"`
	Format   string  `json:"format"`
	SizeMb   float64 `json:"sizeMb"`
	Checksum bool    `json:"checksum"`
	Copies   int     `json:"copies"`
}
type Input struct {
	Records []Record `json:"records"`
}
type Scored struct {
	Record
	Risk         float64
	Completeness float64
}
type Audit struct {
	Scored       []Scored
	MeanRisk     float64
	AtRisk       int
	Completeness float64
	TotalSizeMb  float64
	Warnings     []string
}

var obsolete = map[string]bool{"vhs": true, "betamax": true, "dat": true, "minidv": true, "flv": true, "avi": true}

func demoInput() Input {
	return Input{Records: []Record{
		{"VHS-1987", "Spring Recital 1987", 1987, "vhs", 0, false, 1},
		{"DAT-1994", "Studio rehearsal audio", 1994, "dat", 0, true, 1},
		{"MP4-2021", "River Ballet premiere", 2021, "mp4", 1840, true, 3},
		{"MOV-2019", "Backstage interviews", 2019, "mov", 960, false, 2},
		{"FLV-2009", "Web clip, street battle", 2009, "flv", 84, true, 1},
		{"MP4-2023", "Dawn Finale, full cast", 2023, "mp4", 2210, true, 2},
	}}
}

func analyze(in Input) (Audit, error) {
	if len(in.Records) == 0 {
		return Audit{}, fmt.Errorf("input needs a non-empty \"records\" array")
	}
	var a Audit
	seen := map[string]bool{}
	for _, r := range in.Records {
		if strings.TrimSpace(r.ID) == "" || strings.TrimSpace(r.Format) == "" {
			return Audit{}, fmt.Errorf("each record needs id and format")
		}
		risk := 0.0
		if r.Copies <= 1 {
			risk += 40
			seen["single_copy"] = true
		}
		if !r.Checksum {
			risk += 30
			seen["missing_checksum"] = true
		}
		if obsolete[strings.ToLower(r.Format)] {
			risk += 30
			seen["obsolete_format"] = true
		}
		if risk > 100 {
			risk = 100
		}
		fields := 0
		if strings.TrimSpace(r.Title) != "" {
			fields++
		}
		if r.Year > 0 {
			fields++
		}
		if strings.TrimSpace(r.Format) != "" {
			fields++
		}
		if r.Copies > 0 {
			fields++
		}
		if r.SizeMb > 0 || r.Checksum {
			fields++
		}
		comp := float64(fields) / 5 * 100
		a.Scored = append(a.Scored, Scored{r, risk, comp})
		a.MeanRisk += risk
		a.Completeness += comp
		a.TotalSizeMb += r.SizeMb
		if risk >= 60 {
			a.AtRisk++
		}
	}
	n := float64(len(in.Records))
	a.MeanRisk = round1(a.MeanRisk / n)
	a.Completeness = round1(a.Completeness / n)
	sort.SliceStable(a.Scored, func(i, j int) bool { return a.Scored[i].Risk > a.Scored[j].Risk })
	for _, wcode := range []string{"single_copy", "missing_checksum", "obsolete_format"} {
		if seen[wcode] {
			a.Warnings = append(a.Warnings, wcode)
		}
	}
	if a.Warnings == nil {
		a.Warnings = []string{}
	}
	return a, nil
}
func round1(v float64) float64 { return float64(int(v*10+0.5)) / 10 }
