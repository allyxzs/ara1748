package main

import (
	"fmt"
	"math"
)

// Kayak/canoe core: boat base pace plus extra paddlers, river current and
// headwind give speed and time; river class drives a safety score and a
// portage estimate. Local only, standard library only.

type Input struct {
	DistanceKm float64 `json:"distance_km"`
	FlowKmh    float64 `json:"flow_kmh"`
	Paddlers   int     `json:"paddlers"`
	Boat       string  `json:"boat"` // kayak|canoe
	RiverClass int     `json:"river_class"`
	WindKmh    float64 `json:"wind_kmh"`
}

type Report struct {
	Boat        string
	DistanceKm  float64
	Paddlers    int
	RiverClass  int
	SpeedKmh    float64
	TimeMin     float64
	PaceMinKm   float64
	Breaks      int
	Portages    int
	WaterL      float64
	Kcal        float64
	Safety      float64
	Verdict     string
	SegmentMin  []int
}

func clamp(v, lo, hi float64) float64 {
	if math.IsNaN(v) {
		return lo
	}
	return math.Max(lo, math.Min(hi, v))
}

func FormatClock(minutes float64) string {
	m := int(math.Round(math.Max(0, minutes)))
	return fmt.Sprintf("%d:%02d", m/60, m%60)
}

func Analyze(in Input) Report {
	distance := clamp(in.DistanceKm, 0.5, 300)
	flow := clamp(in.FlowKmh, -5, 15)
	paddlers := in.Paddlers
	if paddlers < 1 {
		paddlers = 1
	}
	if paddlers > 8 {
		paddlers = 8
	}
	boat := in.Boat
	base := 6.5 // kayak
	if boat == "canoe" {
		base = 5.6
	} else {
		boat = "kayak"
	}
	class := in.RiverClass
	if class < 1 {
		class = 1
	}
	if class > 5 {
		class = 5
	}
	wind := clamp(in.WindKmh, 0, 80)
	speed := base + 0.35*float64(paddlers-1) + flow - 0.06*wind
	if speed < 1.5 {
		speed = 1.5
	}
	timeH := distance / speed
	breaks := int(timeH / 1.5)
	portages := 0
	switch {
	case class >= 4:
		portages = int(math.Ceil(distance / 8))
	case class == 3:
		portages = int(math.Ceil(distance / 15))
	}
	safety := 100 - float64(class-1)*14 - math.Max(0, wind-15)*1.2
	if paddlers == 1 {
		safety -= 8 // solo paddling penalty
	}
	safety = clamp(safety, 0, 100)
	verdict := "go"
	if safety < 50 {
		verdict = "no_go"
	} else if safety < 75 {
		verdict = "caution"
	}
	// Six river segments; rapids segments run slower per kilometre.
	factors := []float64{1.0, 0.85, 1.15, 0.9, 1.1, 1.0}
	sum := 0.0
	for _, f := range factors {
		sum += f
	}
	segments := make([]int, len(factors))
	for i, f := range factors {
		segments[i] = int(math.Round(timeH * 60 * f / sum))
	}
	return Report{
		Boat: boat, DistanceKm: distance, Paddlers: paddlers, RiverClass: class,
		SpeedKmh: speed, TimeMin: timeH * 60, PaceMinKm: 60 / speed,
		Breaks: breaks, Portages: portages,
		WaterL: 0.5*timeH + 0.5, Kcal: timeH * 420,
		Safety: safety, Verdict: verdict, SegmentMin: segments,
	}
}

func DemoInput() Input {
	return Input{DistanceKm: 18, FlowKmh: 2, Paddlers: 2, Boat: "kayak", RiverClass: 3, WindKmh: 9}
}
