# ARA 1444 — Exomoon Hunter

[English](README.md) · [Português](README.pt-BR.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="120" alt="logo">

> Los tránsitos llegan adelantados, luego atrasados: algo tira del planeta.

## Qué hace

Genera una serie determinística de tránsitos con oscilación temporal sinusoidal, ajusta una efeméride lineal por mínimos cuadrados e informa residuos O−C, RMS, amplitud recuperada, razón de radios planeta/estrella desde la profundidad y un veredicto honesto candidate/weak/none. Interfaz trilingüe EN/PT/ES con gráfico de barras O−C.

![print](assets/print.png)

Demo determinística (sin conexión, datos ficticios fijos, fecha de referencia 2026-12-18):

```text
fitted period (days): 9.999877
recovered amplitude (min): 12.79
verdict: candidate
{"period_days_fit":9.999877,"rms_min":8.31,"amplitude_min":12.79,"max_abs_oc_min":13.58,"radius_ratio":0.0894,"verdict":"candidate","residuals_min":[-1.95,9.9,3.82,-10.58,-10.9,3.62,10.95,0.09,-11.99,-6.47,8.45,10.11,-3.76,-11.59,-1.07,11.9,7.67,-6.99,-9.29,4.58,13.58,4.16,-8.94,-5.31]}
```

Gráfico generado por el propio agente (comando `grafico`):

![grafico](assets/grafico.svg)

## Cómo ejecutarlo

```sh
./bin/ara1444 demo
./bin/ara1444 hunt exemplo/transitos.json
./bin/ara1444 grafico assets/grafico.svg
./bin/ara1444 serve   # http://127.0.0.1:14440
```

Go 1.22+, solo biblioteca estándar, cero dependencias. `--lang en|pt|es` localiza las etiquetas de la CLI.

## API local

- `GET /api/health` → `{"ok":true,"agente":"ara1444","porta":14440}`
- `GET /api/demo`
- `POST /api/hunt` with JSON `{"period_days": 10, "amplitude_min": 12, "depth_ppm": 8000, "n_transits": 24}`

## Pruebas

```sh
make check
```

Las pruebas Go cubren el ajuste de efeméride, umbrales del veredicto, handlers HTTP, la página trilingüe (mismas claves i18n en EN/PT/ES, selector, preferencia guardada) y los tres README enlazados.

## Privacidad

Local y privado: escucha solo en 127.0.0.1:14440, sin llamadas de red, sin telemetría, nada almacenado.

## Límites honestos

Límites honestos: sin fotometría real, sin dinámica de N cuerpos, sin modelo de ruido; las exolunas reales exigen datos de telescopio y ajustes dinámicos. Este laboratorio enseña la idea del O−C.

## Licencia

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
