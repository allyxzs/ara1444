package main

import (
	"fmt"
	"math"
	"strings"
)

func GraficoSVG() string {
	r := Demo()
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="900" height="500" viewBox="0 0 900 500"><rect width="900" height="500" fill="#070b14"/>`)
	b.WriteString(`<text x="60" y="45" font-family="sans-serif" font-size="26" font-weight="bold" fill="#eef2ff">O-C residuals: transit timing variations</text>`)
	b.WriteString(`<line x1="60" y1="260" x2="840" y2="260" stroke="#c8d2f0" stroke-width="2"/>`)
	maxAbs := math.Max(r.MaxAbsOCMin, 1)
	for i, v := range r.ResidualsMin {
		h := math.Abs(v) / maxAbs * 180
		x := 70 + float64(i)*32
		y := 260.0
		if v >= 0 {
			y = 260 - h
		}
		color := "#6ee7b7"
		if v < 0 {
			color = "#38bdf8"
		}
		fmt.Fprintf(&b, `<rect x="%.0f" y="%.1f" width="22" height="%.1f" rx="4" fill="%s"/>`, x, y, h, color)
	}
	b.WriteString(`<text x="60" y="470" font-family="sans-serif" font-size="16" fill="#aab6d3">24 transits · ARA 1444 · synthetic sinusoid, linear ephemeris removed</text></svg>` + "\n")
	return b.String()
}
