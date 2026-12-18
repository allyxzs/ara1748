# ARA 1748 — Caderno de Caiaque e Canoa

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="ARA 1748 logo">

> Classe do rio, correnteza e vento — pontuados com honestidade antes de entrar.

## O que faz

Caderno de remada para caiaque e canoa: distância, correnteza, tamanho da tripulação, tipo de barco, classe do rio (1–5) e vento contra viram velocidade, tempo e ritmo, paradas de descanso, portagens estimadas, água e calorias por pessoa, e índice de segurança com veredito vai / cautela / não vai (remar sozinho é penalizado). A página desenha o curso na curva do rio com corredeiras proporcionais à classe e traz checklist de segurança na entrada.

![print](assets/print.png)

![grafico](assets/grafico.svg)

## Demo (offline, determinística)

```console
$ ./bin/ara1748 demo
kayak | 18.0 km | class 3 | 2 paddlers
speed 8.3 km/h | time 2:10 | pace 7.2 min/km | breaks 1 | portages 2
water 1.6 L/person | est. 910 kcal/person | safety 72/100 | verdict: caution
```

## Como rodar

```console
./bin/ara1748 serve        # http://127.0.0.1:17480
./bin/ara1748 plan exemplo/rio.json
./bin/ara1748 grafico assets/grafico.svg
make check
```

Só local: o servidor escuta em `127.0.0.1:17480`. Sem rede, sem telemetria, sem dependências — só a biblioteca padrão do Go. A interface é trilíngue completa (seletor EN/PT/ES, preferência salva no navegador, inglês padrão).

## API

`GET /api/health` → `{"ok":true,"agente":"ara1748","porta":17480}` · `GET /api/demo` · `POST /api/plan` com o JSON de exemplo.

## Testes

`make check` roda vet e a suíte de testes (incluindo cobertura trilíngue de UI/READMEs), regenera o gráfico e compara byte a byte, e executa a demo e o comando principal no exemplo incluído.

## Privacidade

Tudo roda na sua máquina. Seus dados nunca saem de `127.0.0.1`; a única preferência guardada é o idioma da interface no localStorage.

## Limites honestos

Os dados da demo são fictícios e determinísticos. As velocidades misturam ritmos base fixos do barco com correnteza e vento; rios reais mudam com nível, obstáculos e habilidade. Portagens são estimativas grosseiras e o índice de segurança é uma heurística simples — ele não enxerga troncos, barragens nem tempestade rio acima.

⚠️ Isto é um apoio de planejamento, não substitui conhecimento local do rio, réguas e avisos oficiais nem treinamento de resgate. Use colete ajustado, deixe plano de flutuação, reconheça o que não dá para ver e nunca desça classe acima da sua habilidade.

## Licença

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
