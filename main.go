package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func printReport(r Report) {
	fmt.Printf("%s | %.1f km | class %d | %d paddlers\n", r.Boat, r.DistanceKm, r.RiverClass, r.Paddlers)
	fmt.Printf("speed %.1f km/h | time %s | pace %.1f min/km | breaks %d | portages %d\n",
		r.SpeedKmh, FormatClock(r.TimeMin), r.PaceMinKm, r.Breaks, r.Portages)
	fmt.Printf("water %.1f L/person | est. %.0f kcal/person | safety %.0f/100 | verdict: %s\n",
		r.WaterL, r.Kcal, r.Safety, r.Verdict)
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: ara1748 <demo|plan <file.json>|grafico [out.svg]|serve|--version>")
		os.Exit(1)
	}
	switch args[0] {
	case "--version", "version":
		fmt.Println("ara1748 1.0.0")
	case "demo":
		printReport(Analyze(DemoInput()))
	case "plan":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1748 plan <file.json>")
			os.Exit(1)
		}
		data, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var in Input
		if err := json.Unmarshal(data, &in); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printReport(Analyze(in))
	case "grafico":
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(GraficoSVG()), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			fmt.Println("wrote", args[1])
		} else {
			fmt.Print(GraficoSVG())
		}
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "usage: ara1748 <demo|plan <file.json>|grafico [out.svg]|serve|--version>")
		os.Exit(1)
	}
}
