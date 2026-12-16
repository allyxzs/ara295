package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
)

const porta = 2950

func novoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("content-type", "text/html; charset=utf-8")
		io.WriteString(w, paginaHTML)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("content-type", "application/json; charset=utf-8")
		fmt.Fprintf(w, `{"ok":true,"agente":"ara295","porta":%d}`, porta)
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("content-type", "application/json; charset=utf-8")
		json.NewEncoder(w).Encode(demo())
	})
	mux.HandleFunc("/api/analisar", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, `{"erro":"use POST"}`, http.StatusMethodNotAllowed)
			return
		}
		var e Entrada
		dec := json.NewDecoder(io.LimitReader(r.Body, 1_000_000))
		if err := dec.Decode(&e); err != nil {
			w.Header().Set("content-type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"erro": err.Error()})
			return
		}
		a, err := analisar(e)
		w.Header().Set("content-type", "application/json; charset=utf-8")
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"erro": err.Error()})
			return
		}
		json.NewEncoder(w).Encode(a)
	})
	return mux
}

func servir() error {
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", porta))
	if err != nil {
		return err
	}
	fmt.Printf("ARA 295 · Memória Coletiva em http://127.0.0.1:%d\n", porta)
	return http.Serve(ln, novoMux())
}
