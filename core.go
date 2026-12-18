package main

import (
	"fmt"
	"math"
)

type Input struct {
	PeriodDays   float64 `json:"period_days"`
	AmplitudeMin float64 `json:"amplitude_min"`
	DepthPPM     float64 `json:"depth_ppm"`
	NTransits    int     `json:"n_transits"`
}

type Result struct {
	PeriodDaysFit float64   `json:"period_days_fit"`
	RMSMin        float64   `json:"rms_min"`
	AmplitudeMin  float64   `json:"amplitude_min"`
	MaxAbsOCMin   float64   `json:"max_abs_oc_min"`
	RadiusRatio   float64   `json:"radius_ratio"`
	Verdict       string    `json:"verdict"`
	ResidualsMin  []float64 `json:"residuals_min"`
}

func round(x float64, p float64) float64 { f := math.Pow(10, p); return math.Round(x*f) / f }

// Hunt synthesizes transits with a sinusoidal TTV (moon period 47 d),
// fits a linear ephemeris by least squares and reports O-C statistics.
func Hunt(in Input) (Result, error) {
	if in.PeriodDays <= 0 || in.PeriodDays > 1000 {
		return Result{}, fmt.Errorf("period_days out of range")
	}
	if in.AmplitudeMin < 0 || in.AmplitudeMin > 10000 {
		return Result{}, fmt.Errorf("amplitude_min out of range")
	}
	if in.DepthPPM <= 0 || in.DepthPPM >= 1e6 {
		return Result{}, fmt.Errorf("depth_ppm out of range")
	}
	n := in.NTransits
	if n == 0 {
		n = 24
	}
	if n < 5 || n > 500 {
		return Result{}, fmt.Errorf("n_transits out of range 5..500")
	}
	times := make([]float64, n)
	for i := 0; i < n; i++ {
		t := float64(i) * in.PeriodDays
		times[i] = t + (in.AmplitudeMin/1440.0)*math.Sin(2*math.Pi*t/47.0)
	}
	// Least-squares fit time = t0 + period*epoch.
	var sx, sy, sxx, sxy float64
	for i, t := range times {
		x := float64(i)
		sx += x
		sy += t
		sxx += x * x
		sxy += x * t
	}
	fn := float64(n)
	period := (fn*sxy - sx*sy) / (fn*sxx - sx*sx)
	t0 := (sy - period*sx) / fn
	res := make([]float64, n)
	var ss, maxAbs, mn, mx float64
	mn, mx = 1e18, -1e18
	for i, t := range times {
		oc := (t - (t0 + period*float64(i))) * 1440.0
		res[i] = round(oc, 2)
		ss += oc * oc
		if math.Abs(oc) > maxAbs {
			maxAbs = math.Abs(oc)
		}
		mn = math.Min(mn, oc)
		mx = math.Max(mx, oc)
	}
	amp := (mx - mn) / 2
	verdict := "none"
	if amp >= 5 {
		verdict = "candidate"
	} else if amp >= 1 {
		verdict = "weak"
	}
	return Result{
		PeriodDaysFit: round(period, 6), RMSMin: round(math.Sqrt(ss/fn), 2),
		AmplitudeMin: round(amp, 2), MaxAbsOCMin: round(maxAbs, 2),
		RadiusRatio: round(math.Sqrt(in.DepthPPM/1e6), 4), Verdict: verdict,
		ResidualsMin: res,
	}, nil
}

func Demo() Result {
	r, _ := Hunt(Input{PeriodDays: 10, AmplitudeMin: 12, DepthPPM: 8000, NTransits: 24})
	return r
}
