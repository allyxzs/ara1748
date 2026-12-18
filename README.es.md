# ARA 1748 — Cuaderno de Kayak y Canoa

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="ARA 1748 logo">

> Clase del río, corriente y viento — puntuados con honestidad antes de entrar.

## Qué hace

Cuaderno de remo para kayak y canoa: distancia, corriente, tamaño de la tripulación, tipo de bote, clase del río (1–5) y viento en contra se vuelven velocidad, tiempo y ritmo, paradas de descanso, porteos estimados, agua y calorías por persona, e índice de seguridad con veredicto adelante / precaución / no salir (remar en solitario penaliza). La página dibuja el curso en la curva del río con rápidos según la clase e incluye lista de seguridad en la entrada.

![print](assets/print.png)

![grafico](assets/grafico.svg)

## Demo (offline, determinista)

```console
$ ./bin/ara1748 demo
kayak | 18.0 km | class 3 | 2 paddlers
speed 8.3 km/h | time 2:10 | pace 7.2 min/km | breaks 1 | portages 2
water 1.6 L/person | est. 910 kcal/person | safety 72/100 | verdict: caution
```

## Cómo ejecutarlo

```console
./bin/ara1748 serve        # http://127.0.0.1:17480
./bin/ara1748 plan exemplo/rio.json
./bin/ara1748 grafico assets/grafico.svg
make check
```

Solo local: el servidor escucha en `127.0.0.1:17480`. Sin red, sin telemetría, sin dependencias — solo la biblioteca estándar de Go. La interfaz es trilingüe completa (selector EN/PT/ES, preferencia guardada en el navegador, inglés por defecto).

## API

`GET /api/health` → `{"ok":true,"agente":"ara1748","porta":17480}` · `GET /api/demo` · `POST /api/plan` con el JSON de ejemplo.

## Pruebas

`make check` ejecuta vet y la suite de pruebas (incluida la cobertura trilingüe de UI/README), regenera el gráfico y lo compara byte a byte, y corre la demo y el comando principal con el ejemplo incluido.

## Privacidad

Todo corre en tu máquina. Tus datos nunca salen de `127.0.0.1`; la única preferencia guardada es el idioma de la interfaz en localStorage.

## Límites honestos

Los datos de la demo son ficticios y deterministas. Las velocidades mezclan ritmos base fijos del bote con corriente y viento; los ríos reales cambian con el nivel, los obstáculos y la habilidad. Los porteos son estimaciones aproximadas y el índice de seguridad es una heurística simple: no ve troncos, presas ni tormentas río arriba.

⚠️ Esto es una ayuda de planificación, no sustituye el conocimiento local del río, los aforos y avisos oficiales ni la formación en rescate. Usa chaleco ajustado, deja un plan de flotación, reconoce lo que no se ve y nunca bajes una clase sobre tu habilidad.

## Licencia

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
