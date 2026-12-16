package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestServidor(t *testing.T) {
	srv := httptest.NewServer(novoMux())
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	var health map[string]any
	json.NewDecoder(resp.Body).Decode(&health)
	resp.Body.Close()
	if health["agente"] != "ara295" || health["porta"] != float64(2950) || health["ok"] != true {
		t.Fatalf("health inesperado: %v", health)
	}

	resp, err = http.Get(srv.URL + "/api/demo")
	if err != nil {
		t.Fatal(err)
	}
	var a Analise
	json.NewDecoder(resp.Body).Decode(&a)
	resp.Body.Close()
	if a.Total != 9 || a.SemConsentimento != 1 {
		t.Fatalf("demo inesperada: %+v", a)
	}

	resp, err = http.Get(srv.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	pagina, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if !strings.Contains(string(pagina), "Memória Coletiva") {
		t.Fatal("página sem título")
	}

	corpo := `{"arquivo":"Teste","historias":[{"titulo":"H","narrador":"N","ano":2000,"temas":["x"],"consentimento":"publico","duracaoMin":10,"transcricao":true}]}`
	resp, err = http.Post(srv.URL+"/api/analisar", "application/json", strings.NewReader(corpo))
	if err != nil {
		t.Fatal(err)
	}
	var post Analise
	json.NewDecoder(resp.Body).Decode(&post)
	resp.Body.Close()
	if resp.StatusCode != 200 || post.PublicaveisPct != 100 {
		t.Fatalf("POST inesperado: %d %+v", resp.StatusCode, post)
	}
}
