package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func pedir(metodo, caminho, corpo string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(metodo, caminho, strings.NewReader(corpo))
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, req)
	return rec
}

func TestHealth(t *testing.T) {
	rec := pedir(http.MethodGet, "/api/health", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"agente":"ara776"`) ||
		!strings.Contains(rec.Body.String(), `"porta":7760`) {
		t.Fatalf("health inesperado: %d %s", rec.Code, rec.Body.String())
	}
}

func TestDemoEAnalisar(t *testing.T) {
	rec := pedir(http.MethodGet, "/api/demo", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"orfaos":2`) {
		t.Fatalf("demo inesperada: %d %s", rec.Code, rec.Body.String())
	}
	rec = pedir(http.MethodPost, "/api/analisar", jsonDemo)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"total":8`) {
		t.Fatalf("analisar inesperado: %d %s", rec.Code, rec.Body.String())
	}
	rec = pedir(http.MethodPost, "/api/analisar", "lixo")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("lixo deveria dar 400, deu %d", rec.Code)
	}
}

func TestPaginaE404(t *testing.T) {
	rec := pedir(http.MethodGet, "/", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "acampamento") ||
		!strings.Contains(rec.Body.String(), "tenda") {
		t.Fatalf("página inesperada: %d", rec.Code)
	}
	if pedir(http.MethodGet, "/nada", "").Code != http.StatusNotFound {
		t.Fatal("rota desconhecida deveria dar 404")
	}
	if pedir(http.MethodDelete, "/api/demo", "").Code != http.StatusMethodNotAllowed {
		t.Fatal("DELETE em /api/demo deveria dar 405")
	}
}
