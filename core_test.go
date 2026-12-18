package main

import (
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestDemoCandidate(t *testing.T) {
	r := Demo()
	if r.Verdict != "candidate" {
		t.Fatalf("verdict=%s", r.Verdict)
	}
	if math.Abs(r.PeriodDaysFit-10) > 0.01 {
		t.Fatalf("period=%v", r.PeriodDaysFit)
	}
	if r.AmplitudeMin < 8 || r.AmplitudeMin > 14 {
		t.Fatalf("amp=%v", r.AmplitudeMin)
	}
	if len(r.ResidualsMin) != 24 {
		t.Fatalf("residuals=%d", len(r.ResidualsMin))
	}
}

func TestNoMoonNoSignal(t *testing.T) {
	r, err := Hunt(Input{PeriodDays: 10, AmplitudeMin: 0, DepthPPM: 8000})
	if err != nil || r.Verdict != "none" || r.RMSMin != 0 {
		t.Fatalf("%+v %v", r, err)
	}
}

func TestRadiusRatio(t *testing.T) {
	r, _ := Hunt(Input{PeriodDays: 5, AmplitudeMin: 2, DepthPPM: 10000})
	if math.Abs(r.RadiusRatio-0.1) > 1e-9 {
		t.Fatalf("ratio=%v", r.RadiusRatio)
	}
}

func TestInvalid(t *testing.T) {
	if _, err := Hunt(Input{PeriodDays: 0, DepthPPM: 10}); err == nil {
		t.Fatal("expected error")
	}
	if _, err := Hunt(Input{PeriodDays: 10, DepthPPM: 2e6}); err == nil {
		t.Fatal("expected error")
	}
}

func TestGraficoDeterministic(t *testing.T) {
	if GraficoSVG() != GraficoSVG() || !strings.Contains(GraficoSVG(), "<svg") {
		t.Fatal("grafico")
	}
}

func TestHealthAndHuntAPI(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"agente":"ara1444"`) {
		t.Fatalf("health %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/api/hunt", strings.NewReader(`{"period_days":10,"amplitude_min":12,"depth_ppm":8000}`))
	handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "candidate") {
		t.Fatalf("hunt %d %s", rec.Code, rec.Body.String())
	}
}

func TestTrilingualPage(t *testing.T) {
	m := regexp.MustCompile(`(?s)const I18N=(\{.*?\});\nlet lang`).FindStringSubmatch(pagina)
	if m == nil {
		t.Fatal("I18N not found")
	}
	var d map[string]map[string]string
	if err := json.Unmarshal([]byte(m[1]), &d); err != nil {
		t.Fatal(err)
	}
	if len(d) != 3 || len(d["en"]) != len(d["pt"]) || len(d["en"]) != len(d["es"]) {
		t.Fatalf("key counts %d %d %d", len(d["en"]), len(d["pt"]), len(d["es"]))
	}
	for k := range d["en"] {
		if _, ok := d["pt"][k]; !ok {
			t.Fatalf("pt missing %s", k)
		}
		if _, ok := d["es"][k]; !ok {
			t.Fatalf("es missing %s", k)
		}
	}
	for _, s := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "localStorage", "ara1444-lang"} {
		if !strings.Contains(pagina, s) {
			t.Fatalf("missing %s", s)
		}
	}
}

func TestReadmesLinked(t *testing.T) {
	en, err := os.ReadFile("README.md")
	if err != nil || !strings.Contains(string(en), "README.pt-BR.md") || !strings.Contains(string(en), "README.es.md") {
		t.Fatal("README links")
	}
	for _, f := range []string{"README.pt-BR.md", "README.es.md"} {
		b, err := os.ReadFile(f)
		if err != nil || !strings.Contains(string(b), "README.md") {
			t.Fatalf("%s links", f)
		}
	}
}
