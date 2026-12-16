package main

// ARA 295 — Memória Coletiva: histórias orais e arquivos da comunidade.
// Consentimento de arquivo é o coração: sem consentimento, não publica.

import (
	"fmt"
	"sort"
	"strings"
)

type Historia struct {
	Titulo        string   `json:"titulo"`
	Narrador      string   `json:"narrador"`
	Ano           int      `json:"ano"`
	Temas         []string `json:"temas"`
	Consentimento string   `json:"consentimento"` // publico | restrito | arquivo | "" (sem registro)
	DuracaoMin    int      `json:"duracaoMin"`
	Transcricao   bool     `json:"transcricao"`
	Contato       string   `json:"contato,omitempty"`
}

type Entrada struct {
	Arquivo   string     `json:"arquivo"`
	Historias []Historia `json:"historias"`
	Token     string     `json:"token,omitempty"`
}

type Decada struct {
	Decada int `json:"decada"`
	Total  int `json:"total"`
}

type Tema struct {
	Tema  string `json:"tema"`
	Total int    `json:"total"`
}

type HistoriaResumo struct {
	Titulo        string   `json:"titulo"`
	Narrador      string   `json:"narrador"`
	Ano           int      `json:"ano"`
	Temas         []string `json:"temas"`
	Consentimento string   `json:"consentimento"`
	Publicavel    bool     `json:"publicavel"`
	Contato       string   `json:"contato"`
}

type Analise struct {
	Arquivo          string           `json:"arquivo"`
	Total            int              `json:"total"`
	Narradores       int              `json:"narradores"`
	Publicas         int              `json:"publicas"`
	Restritas        int              `json:"restritas"`
	SomenteArquivo   int              `json:"somenteArquivo"`
	SemConsentimento int              `json:"semConsentimento"`
	PublicaveisPct   int              `json:"publicaveisPct"`
	TranscritasPct   int              `json:"transcritasPct"`
	CompletudePct    int              `json:"completudePct"`
	DuracaoTotalMin  int              `json:"duracaoTotalMin"`
	Decadas          []Decada         `json:"decadas"`
	Temas            []Tema           `json:"temas"`
	Alertas          []string         `json:"alertas"`
	Historias        []HistoriaResumo `json:"historias"`
	TokenMascarado   string           `json:"tokenMascarado,omitempty"`
}

func mascararContato(c string) string {
	c = strings.TrimSpace(c)
	if c == "" {
		return "—"
	}
	if i := strings.Index(c, "@"); i > 0 {
		return c[:1] + "***" + c[i:]
	}
	digitos := ""
	for _, r := range c {
		if r >= '0' && r <= '9' {
			digitos += string(r)
		}
	}
	if len(digitos) >= 4 {
		return "***" + digitos[len(digitos)-4:]
	}
	return "***"
}

func mascararSegredo(s string) string {
	if s == "" {
		return ""
	}
	if len(s) <= 4 {
		return "****"
	}
	return s[:2] + "****" + s[len(s)-2:]
}

func validar(e Entrada) error {
	if strings.TrimSpace(e.Arquivo) == "" {
		return fmt.Errorf("arquivo é obrigatório")
	}
	if len(e.Historias) == 0 {
		return fmt.Errorf("historias não pode ser vazio")
	}
	for _, h := range e.Historias {
		switch h.Consentimento {
		case "publico", "restrito", "arquivo", "":
		default:
			return fmt.Errorf("consentimento inválido em %q: %q", h.Titulo, h.Consentimento)
		}
	}
	return nil
}

func analisar(e Entrada) (Analise, error) {
	if err := validar(e); err != nil {
		return Analise{}, err
	}
	a := Analise{Arquivo: e.Arquivo, Total: len(e.Historias)}
	narradores := map[string]bool{}
	porDecada := map[int]int{}
	porTema := map[string]int{}
	transcritas := 0
	camposPreenchidos, camposTotal := 0, 0

	historias := make([]Historia, len(e.Historias))
	copy(historias, e.Historias)
	sort.SliceStable(historias, func(i, j int) bool { return historias[i].Ano < historias[j].Ano })

	for _, h := range historias {
		if h.Narrador != "" {
			narradores[h.Narrador] = true
		}
		switch h.Consentimento {
		case "publico":
			a.Publicas++
		case "restrito":
			a.Restritas++
		case "arquivo":
			a.SomenteArquivo++
		default:
			a.SemConsentimento++
			a.Alertas = append(a.Alertas, fmt.Sprintf("%q (%s) está sem consentimento registrado: NÃO publicar até registrar.", h.Titulo, h.Narrador))
		}
		if h.Consentimento == "restrito" {
			a.Alertas = append(a.Alertas, fmt.Sprintf("%q é restrita: circulação só dentro da comunidade.", h.Titulo))
		}
		if h.Ano > 2026 {
			a.Alertas = append(a.Alertas, fmt.Sprintf("%q tem ano futuro (%d): conferir a data.", h.Titulo, h.Ano))
		} else if h.Ano > 0 {
			porDecada[h.Ano/10*10]++
		}
		for _, t := range h.Temas {
			porTema[t]++
		}
		if h.Transcricao {
			transcritas++
		} else if h.DuracaoMin > 0 {
			a.Alertas = append(a.Alertas, fmt.Sprintf("%q ainda não tem transcrição: áudio sem texto é difícil de buscar e preservar.", h.Titulo))
		}
		a.DuracaoTotalMin += h.DuracaoMin

		for _, ok := range []bool{h.Titulo != "", h.Narrador != "", h.Ano > 0, len(h.Temas) > 0, h.Consentimento != "", h.Transcricao} {
			camposTotal++
			if ok {
				camposPreenchidos++
			}
		}
		a.Historias = append(a.Historias, HistoriaResumo{
			Titulo: h.Titulo, Narrador: h.Narrador, Ano: h.Ano, Temas: h.Temas,
			Consentimento: h.Consentimento, Publicavel: h.Consentimento == "publico",
			Contato: mascararContato(h.Contato),
		})
	}
	a.Narradores = len(narradores)
	pct := func(n, d int) int {
		if d == 0 {
			return 0
		}
		return int(float64(n)/float64(d)*100 + 0.5)
	}
	a.PublicaveisPct = pct(a.Publicas, a.Total)
	a.TranscritasPct = pct(transcritas, a.Total)
	a.CompletudePct = pct(camposPreenchidos, camposTotal)

	for d, n := range porDecada {
		a.Decadas = append(a.Decadas, Decada{d, n})
	}
	sort.Slice(a.Decadas, func(i, j int) bool { return a.Decadas[i].Decada < a.Decadas[j].Decada })
	for t, n := range porTema {
		a.Temas = append(a.Temas, Tema{t, n})
	}
	sort.Slice(a.Temas, func(i, j int) bool {
		if a.Temas[i].Total != a.Temas[j].Total {
			return a.Temas[i].Total > a.Temas[j].Total
		}
		return a.Temas[i].Tema < a.Temas[j].Tema
	})
	if a.Alertas == nil {
		a.Alertas = []string{}
	}
	a.TokenMascarado = mascararSegredo(e.Token)
	return a, nil
}
