package main

import "fmt"

// Deterministic river-bend chart of the demo trip segments.
func GraficoSVG() string {
	r := Analyze(DemoInput())
	s := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 760 420"><rect width="760" height="420" rx="24" fill="#04141a"/><text x="36" y="52" font-family="sans-serif" font-size="26" font-weight="700" fill="#ecfeff">ARA 1748 — River bend course</text>`
	s += fmt.Sprintf(`<text x="36" y="88" font-family="sans-serif" font-size="16" fill="#9fd8e8">%.0f km · class %d · %s at %.1f km/h · safety %.0f/100</text>`,
		r.DistanceKm, r.RiverClass, FormatClock(r.TimeMin), r.SpeedKmh, r.Safety)
	s += `<path d="M50 320 C 200 165, 320 350, 460 210 S 660 120, 715 150" fill="none" stroke="#164e63" stroke-width="52" stroke-linecap="round"/>`
	s += `<path d="M50 320 C 200 165, 320 350, 460 210 S 660 120, 715 150" fill="none" stroke="#22d3ee" stroke-width="5" stroke-dasharray="3 12" stroke-linecap="round" opacity="0.85"/>`
	for i := 0; i < r.RiverClass*3; i++ {
		x := 110 + i*62
		y := 300 - i*16
		if i%2 == 1 {
			y -= 38
		}
		s += fmt.Sprintf(`<path d="M%d %d q14 -18 28 0" fill="none" stroke="#ecfeff" stroke-width="3" opacity="0.75"/>`, x-14, y+16)
	}
	for i, seg := range r.SegmentMin {
		x := 80 + i*122
		y := 330 - i*30
		if i%2 == 1 {
			y -= 55
		}
		s += fmt.Sprintf(`<circle cx="%d" cy="%d" r="%d" fill="#083344" stroke="#22d3ee" stroke-width="2"/><text x="%d" y="%d" font-family="sans-serif" font-size="13" fill="#a5f3fc" text-anchor="middle">%d min</text>`,
			x, y, 8+seg/4, x, y+42, seg)
	}
	s += `<text x="36" y="398" font-family="sans-serif" font-size="15" fill="#9fd8e8">six segments · rapids ticks scale with river class · put-in to take-out</text></svg>` + "\n"
	return s
}
