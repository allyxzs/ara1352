
package main

import "fmt"

func chartSVG(a Audit) string {
	h := 90 + len(a.Scored)*54
	out := fmt.Sprintf("<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 760 %d\" role=\"img\" aria-label=\"Preservation risk per record\">\n<rect width=\"760\" height=\"%d\" fill=\"#150a24\"/>\n<text x=\"36\" y=\"48\" font-family=\"sans-serif\" font-size=\"26\" font-weight=\"700\" fill=\"#ffffff\">ARA 1352 · preservation risk</text>\n", h, h)
	for i, s := range a.Scored {
		y := 76 + i*54
		w := s.Risk / 100 * 400
		out += fmt.Sprintf("<text x=\"36\" y=\"%d\" font-family=\"sans-serif\" font-size=\"17\" fill=\"#e9e2ff\">%s</text>\n<rect x=\"270\" y=\"%d\" width=\"%.0f\" height=\"26\" rx=\"13\" fill=\"#a78bfa\"/>\n<text x=\"%.0f\" y=\"%d\" font-family=\"sans-serif\" font-size=\"17\" font-weight=\"700\" fill=\"#f472b6\">%.0f</text>\n",
			y+20, s.ID, y, w, 284+w, y+20, s.Risk)
	}
	return out + "</svg>\n"
}
