package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestDemoConsentimento(t *testing.T) {
	a := demo()
	if a.Total != 9 || a.Publicas != 6 || a.Restritas != 1 || a.SomenteArquivo != 1 || a.SemConsentimento != 1 {
		t.Fatalf("contagens inesperadas: %+v", a)
	}
	if a.PublicaveisPct != 67 || a.TranscritasPct != 78 {
		t.Fatalf("percentuais: publicáveis %d transcritas %d", a.PublicaveisPct, a.TranscritasPct)
	}
}

func TestSemConsentimentoNaoPublica(t *testing.T) {
	a := demo()
	for _, h := range a.Historias {
		if h.Consentimento == "" && h.Publicavel {
			t.Fatalf("história sem consentimento marcada publicável: %s", h.Titulo)
		}
	}
	achou := false
	for _, alerta := range a.Alertas {
		if strings.Contains(alerta, "NÃO publicar") {
			achou = true
		}
	}
	if !achou {
		t.Fatal("faltou alerta de não publicar")
	}
}

func TestLinhaDoTempoETemas(t *testing.T) {
	a := demo()
	if len(a.Decadas) != 7 || a.Decadas[0].Decada != 1960 || a.Decadas[6].Decada != 2020 {
		t.Fatalf("décadas inesperadas: %+v", a.Decadas)
	}
	if a.Historias[0].Ano != 1968 || a.Historias[8].Ano != 2024 {
		t.Fatal("histórias fora de ordem cronológica")
	}
	// festa e mutirão aparecem 2 vezes cada
	if a.Temas[0].Total != 2 {
		t.Fatalf("tema mais frequente deveria ter 2: %+v", a.Temas[0])
	}
	if a.DuracaoTotalMin != 274 {
		t.Fatalf("duração total %d, esperado 274", a.DuracaoTotalMin)
	}
}

func TestMascaramento(t *testing.T) {
	if mascararContato("rosa@exemplo.org") != "r***@exemplo.org" {
		t.Fatal("e-mail não mascarado")
	}
	if mascararContato("+55 11 90000-9012") != "***9012" {
		t.Fatal("telefone não mascarado")
	}
	bruto, _ := json.Marshal(demo())
	if strings.Contains(string(bruto), "arquivo-secreto") || strings.Contains(string(bruto), "90000-9012") {
		t.Fatal("segredo vazou no JSON")
	}
}

func TestEntradaInvalida(t *testing.T) {
	if _, err := analisar(Entrada{Arquivo: "x"}); err == nil {
		t.Fatal("sem histórias deveria falhar")
	}
	e := entradaDemo()
	e.Historias[0].Consentimento = "talvez"
	if _, err := analisar(e); err == nil {
		t.Fatal("consentimento inválido deveria falhar")
	}
}

func TestGraficoDeterministico(t *testing.T) {
	if graficoSVG() != graficoSVG() {
		t.Fatal("gráfico não determinístico")
	}
	if !strings.Contains(graficoSVG(), "Histórias publicáveis") {
		t.Fatal("gráfico sem rótulo esperado")
	}
}
