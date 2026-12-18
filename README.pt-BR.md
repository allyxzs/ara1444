# ARA 1444 — Exomoon Hunter

[English](README.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="120" alt="logo">

> Os trânsitos chegam adiantados, depois atrasados — algo puxa o planeta.

## O que faz

Gera uma série determinística de trânsitos com oscilação temporal senoidal, ajusta uma efeméride linear por mínimos quadrados e reporta resíduos O−C, RMS, amplitude recuperada, razão de raios planeta/estrela a partir da profundidade e um veredito honesto candidate/weak/none. Interface trilíngue EN/PT/ES com gráfico de barras O−C.

![print](assets/print.png)

Demo determinística (offline, dados fictícios fixos, data de referência 2026-12-18):

```text
fitted period (days): 9.999877
recovered amplitude (min): 12.79
verdict: candidate
{"period_days_fit":9.999877,"rms_min":8.31,"amplitude_min":12.79,"max_abs_oc_min":13.58,"radius_ratio":0.0894,"verdict":"candidate","residuals_min":[-1.95,9.9,3.82,-10.58,-10.9,3.62,10.95,0.09,-11.99,-6.47,8.45,10.11,-3.76,-11.59,-1.07,11.9,7.67,-6.99,-9.29,4.58,13.58,4.16,-8.94,-5.31]}
```

Gráfico gerado pelo próprio agent (comando `grafico`):

![grafico](assets/grafico.svg)

## Como rodar

```sh
./bin/ara1444 demo
./bin/ara1444 hunt exemplo/transitos.json
./bin/ara1444 grafico assets/grafico.svg
./bin/ara1444 serve   # http://127.0.0.1:14440
```

Go 1.22+, só biblioteca padrão, zero dependências. `--lang en|pt|es` localiza os rótulos da CLI.

## API local

- `GET /api/health` → `{"ok":true,"agente":"ara1444","porta":14440}`
- `GET /api/demo`
- `POST /api/hunt` with JSON `{"period_days": 10, "amplitude_min": 12, "depth_ppm": 8000, "n_transits": 24}`

## Testes

```sh
make check
```

Testes Go cobrem o ajuste de efeméride, limiares do veredito, handlers HTTP, a página trilíngue (mesmas chaves i18n em EN/PT/ES, seletor, preferência salva) e os três READMEs linkados.

## Privacidade

Local e privado: escuta só em 127.0.0.1:14440, sem chamadas de rede, sem telemetria, nada armazenado.

## Limites honestos

Limites honestos: sem fotometria real, sem dinâmica N-corpos, sem modelo de ruído; exoluas reais exigem dados de telescópio e ajustes dinâmicos. Este laboratório ensina a ideia do O−C.

## Licença

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
