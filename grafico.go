package main

import (
	"fmt"
	"html"
	"strings"
)

// ChartSVG renders the demo scores as a deterministic SVG bar chart.
func ChartSVG(r Report) string {
	var b strings.Builder
	h := 90 + len(r.Items)*44
	fmt.Fprintf(&b, "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 760 %d\" width=\"760\" height=\"%d\">\n", h, h)
	fmt.Fprintf(&b, "<rect width=\"760\" height=\"%d\" fill=\"#0b1220\"/>\n", h)
	fmt.Fprintf(&b, "<text x=\"36\" y=\"44\" font-family=\"sans-serif\" font-size=\"24\" font-weight=\"bold\" fill=\"#e8eef8\">%s</text>\n", html.EscapeString(chartTitle))
	for i, it := range r.Items {
		y := 70 + i*44
		w := int(it.Score * 4.2)
		fmt.Fprintf(&b, "<text x=\"36\" y=\"%d\" font-family=\"sans-serif\" font-size=\"15\" fill=\"#c7d3e6\">%s</text>\n", y+17, html.EscapeString(it.Name))
		fmt.Fprintf(&b, "<rect x=\"270\" y=\"%d\" width=\"420\" height=\"20\" rx=\"10\" fill=\"#1e293b\"/>\n", y)
		fmt.Fprintf(&b, "<rect x=\"270\" y=\"%d\" width=\"%d\" height=\"20\" rx=\"10\" fill=\"#a78bfa\"/>\n", y, w)
		fmt.Fprintf(&b, "<text x=\"700\" y=\"%d\" font-family=\"sans-serif\" font-size=\"15\" fill=\"#a78bfa\">%.1f</text>\n", y+17, it.Score)
	}
	b.WriteString("</svg>\n")
	return b.String()
}
