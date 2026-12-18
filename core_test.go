package main

import (
	"math"
	"testing"
)

func TestDemoTotals(t *testing.T) {
	r := Analyze(DemoInput())
	if FormatClock(r.TimeMin) != "2:10" {
		t.Fatalf("time %s", FormatClock(r.TimeMin))
	}
	if math.Abs(r.SpeedKmh-8.31) > 0.01 {
		t.Fatalf("speed %.2f", r.SpeedKmh)
	}
	if r.Safety != 72 || r.Verdict != "caution" {
		t.Fatalf("safety %.0f verdict %s", r.Safety, r.Verdict)
	}
}
func TestCanoeSlowerThanKayak(t *testing.T) {
	in := DemoInput()
	k := Analyze(in)
	in.Boat = "canoe"
	if Analyze(in).SpeedKmh >= k.SpeedKmh {
		t.Fatal("canoe should be slower")
	}
}
func TestCurrentHelpsWindHurts(t *testing.T) {
	in := DemoInput()
	base := Analyze(in).SpeedKmh
	in.FlowKmh += 2
	if Analyze(in).SpeedKmh <= base {
		t.Fatal("current should help")
	}
	in = DemoInput()
	in.WindKmh += 20
	if Analyze(in).SpeedKmh >= base {
		t.Fatal("headwind should hurt")
	}
}
func TestSoloPenaltyAndClass(t *testing.T) {
	in := DemoInput()
	in.Paddlers = 1
	if Analyze(in).Safety != 64 {
		t.Fatalf("solo safety %.0f", Analyze(in).Safety)
	}
	in = DemoInput()
	in.RiverClass = 5
	if Analyze(in).Verdict != "no_go" {
		t.Fatal("class 5 demo should be no_go")
	}
}
func TestCalmClassOneGoes(t *testing.T) {
	r := Analyze(Input{DistanceKm: 10, FlowKmh: 1, Paddlers: 2, Boat: "kayak", RiverClass: 1, WindKmh: 5})
	if r.Verdict != "go" || r.Portages != 0 {
		t.Fatalf("verdict %s portages %d", r.Verdict, r.Portages)
	}
}
func TestPortagesByClass(t *testing.T) {
	in := DemoInput()
	if Analyze(in).Portages != 2 {
		t.Fatalf("class3 portages %d", Analyze(in).Portages)
	}
	in.RiverClass = 4
	if Analyze(in).Portages != 3 {
		t.Fatalf("class4 portages %d", Analyze(in).Portages)
	}
}
func TestSegmentsSumToTime(t *testing.T) {
	r := Analyze(DemoInput())
	sum := 0
	for _, s := range r.SegmentMin {
		sum += s
	}
	if math.Abs(float64(sum)-r.TimeMin) > 3 {
		t.Fatalf("segments %d vs time %.0f", sum, r.TimeMin)
	}
	if len(r.SegmentMin) != 6 {
		t.Fatal("want 6 segments")
	}
}
func TestClamps(t *testing.T) {
	r := Analyze(Input{DistanceKm: 9999, FlowKmh: 99, Paddlers: 99, Boat: "raft", RiverClass: 99, WindKmh: -5})
	if r.Boat != "kayak" || r.RiverClass != 5 || r.Paddlers != 8 || r.DistanceKm != 300 {
		t.Fatalf("clamps %+v", r)
	}
}
func TestGraficoDeterministic(t *testing.T) {
	if GraficoSVG() != GraficoSVG() {
		t.Fatal("grafico not deterministic")
	}
}
