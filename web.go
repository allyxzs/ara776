package main

// Servidor local: só 127.0.0.1, API JSON + página do acampamento.

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func novoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			escreverJSON(w, http.StatusNotFound, map[string]string{"erro": "rota não encontrada"})
			return
		}
		if r.Method != http.MethodGet {
			escreverJSON(w, http.StatusMethodNotAllowed, map[string]string{"erro": "método não permitido nesta rota"})
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, pagina())
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			escreverJSON(w, http.StatusMethodNotAllowed, map[string]string{"erro": "método não permitido nesta rota"})
			return
		}
		escreverJSON(w, http.StatusOK, map[string]any{
			"ok": true, "agente": "ara776", "nome": "Ambientes Efêmeros", "porta": portaPadrao,
		})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			escreverJSON(w, http.StatusMethodNotAllowed, map[string]string{"erro": "método não permitido nesta rota"})
			return
		}
		escreverJSON(w, http.StatusOK, resumoDemo())
	})
	mux.HandleFunc("/api/analisar", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			escreverJSON(w, http.StatusMethodNotAllowed, map[string]string{"erro": "método não permitido nesta rota"})
			return
		}
		corpo, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		if err != nil {
			escreverJSON(w, http.StatusBadRequest, map[string]string{"erro": "corpo ilegível"})
			return
		}
		entrada, err := lerEntrada(string(corpo))
		if err != nil {
			escreverJSON(w, http.StatusBadRequest, map[string]string{"erro": err.Error()})
			return
		}
		escreverJSON(w, http.StatusOK, analisar(entrada))
	})
	return mux
}

func escreverJSON(w http.ResponseWriter, status int, valor any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(valor)
}

func servir(porta int) error {
	fmt.Printf("ARA 776 · Ambientes Efêmeros — acampamento em http://127.0.0.1:%d/ (Ctrl+C para fechar)\n", porta)
	return http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", porta), novoMux())
}
