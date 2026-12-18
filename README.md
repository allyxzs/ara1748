# ARA 1748 — Kayak and Canoe Notebook

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="ARA 1748 logo">

> River class, current and wind — honestly scored before you launch.

## What it does

A paddling notebook for kayak and canoe trips: distance, river current, crew size, boat type, river class (1–5) and headwind become speed, trip time and pace, rest breaks, estimated portages, water and calories per person, and a safety score with a go / caution / no-go verdict (solo paddling is penalised). The web page draws the river-bend course with rapids that scale with class and includes a put-in safety checklist.

![print](assets/print.png)

![grafico](assets/grafico.svg)

## Demo (offline, deterministic)

```console
$ ./bin/ara1748 demo
kayak | 18.0 km | class 3 | 2 paddlers
speed 8.3 km/h | time 2:10 | pace 7.2 min/km | breaks 1 | portages 2
water 1.6 L/person | est. 910 kcal/person | safety 72/100 | verdict: caution
```

## Run it

```console
./bin/ara1748 serve        # http://127.0.0.1:17480
./bin/ara1748 plan exemplo/rio.json
./bin/ara1748 grafico assets/grafico.svg
make check
```

Local only: the server binds to `127.0.0.1:17480`. No network calls, no telemetry, no dependencies — Go standard library only. The web UI is fully trilingual (EN/PT/ES selector, preference saved in your browser, English by default).

## API

`GET /api/health` → `{"ok":true,"agente":"ara1748","porta":17480}` · `GET /api/demo` · `POST /api/plan` with the example JSON.

## Tests

`make check` runs vet plus the test suite (including trilingual UI/README coverage), regenerates the chart and diffs it byte-for-byte, and runs the demo plus the main command on the bundled example.

## Privacy

Everything runs on your machine. Your data never leaves `127.0.0.1`; the only stored preference is the UI language in localStorage.

## Honest limits

Deterministic demo data is fictional. Speeds blend fixed boat base paces with current and wind; real rivers change with level, obstacles and skill. Portage counts are rough estimates, and the safety score is a simple heuristic — it cannot see strainers, dams or weather building upstream.

⚠️ This is a planning aid, not a substitute for local river knowledge, official gauges and warnings, or rescue training. Wear a fitted PFD, leave a float plan, scout what you cannot see, and never run a class above your ability.

## License

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
