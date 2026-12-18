package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func reportJSON(r Report) map[string]any {
	return map[string]any{
		"metrics": []map[string]string{
			{"k": "time", "v": FormatClock(r.TimeMin)},
			{"k": "speed", "v": fmt.Sprintf("%.1f", r.SpeedKmh)},
			{"k": "safety", "v": fmt.Sprintf("%.0f", r.Safety)},
			{"k": "pace", "v": fmt.Sprintf("%.1f", r.PaceMinKm)},
		},
		"rows": []map[string]string{
			{"k": "breaks", "v": fmt.Sprintf("%d", r.Breaks)},
			{"k": "portages", "v": fmt.Sprintf("%d", r.Portages)},
			{"k": "water", "v": fmt.Sprintf("%.1f L", r.WaterL)},
			{"k": "kcal", "v": fmt.Sprintf("%.0f", r.Kcal)},
			{"k": "verdict", "v": "@verdict_" + r.Verdict},
		},
		"hero":        map[string]any{"values": r.SegmentMin},
		"river_class": r.RiverClass,
		"boat":        r.Boat,
	}
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, paginaHTML)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"ok":true,"agente":"ara1748","porta":17480}`)
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, reportJSON(Analyze(DemoInput())))
	})
	mux.HandleFunc("/api/plan", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST only", http.StatusMethodNotAllowed)
			return
		}
		var in Input
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			http.Error(w, "invalid JSON", http.StatusBadRequest)
			return
		}
		writeJSON(w, reportJSON(Analyze(in)))
	})
	return mux
}

func serve() error {
	fmt.Println("ARA 1748 Kayak and Canoe Notebook at http://127.0.0.1:17480")
	return http.ListenAndServe("127.0.0.1:17480", handler())
}
