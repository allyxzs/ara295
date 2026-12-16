package main

import (
	"fmt"
	"strings"
)

// Demo determinística offline: histórias fictícias fixas.
func entradaDemo() Entrada {
	return Entrada{
		Arquivo: "Arquivo oral do bairro — vozes da comunidade",
		Token:   "arquivo-secreto-demo-295",
		Historias: []Historia{
			{Titulo: "A chegada das primeiras famílias", Narrador: "Dona Rosa", Ano: 1968, Temas: []string{"fundação", "migração"}, Consentimento: "publico", DuracaoMin: 42, Transcricao: true, Contato: "rosa@exemplo.org"},
			{Titulo: "A enchente de 74 e o mutirão", Narrador: "Seu Jorge", Ano: 1974, Temas: []string{"mutirão", "rio"}, Consentimento: "publico", DuracaoMin: 35, Transcricao: true},
			{Titulo: "O time de várzea do campinho", Narrador: "Zé Carlos", Ano: 1983, Temas: []string{"futebol", "juventude"}, Consentimento: "publico", DuracaoMin: 28, Transcricao: true},
			{Titulo: "A biblioteca na garagem da Lúcia", Narrador: "Lúcia Mendes", Ano: 1991, Temas: []string{"leitura", "educação"}, Consentimento: "publico", DuracaoMin: 31, Transcricao: true, Contato: "+55 11 90000-9012"},
			{Titulo: "A festa junina da rua fechada", Narrador: "Família Prado", Ano: 1998, Temas: []string{"festa", "rua"}, Consentimento: "restrito", DuracaoMin: 24, Transcricao: true},
			{Titulo: "O fechamento da fábrica de tecidos", Narrador: "Marta Vieira", Ano: 2005, Temas: []string{"trabalho", "fábrica"}, Consentimento: "arquivo", DuracaoMin: 47, Transcricao: false},
			{Titulo: "A horta comunitária do terreno baldio", Narrador: "Coletivo Verde", Ano: 2014, Temas: []string{"horta", "mutirão"}, Consentimento: "publico", DuracaoMin: 22, Transcricao: true},
			{Titulo: "O grupo de mensagens que virou rede de apoio", Narrador: "Ana Beatriz", Ano: 2020, Temas: []string{"rede de apoio", "internet"}, Consentimento: "publico", DuracaoMin: 19, Transcricao: true},
			{Titulo: "História do sino da capela", Narrador: "Padre Anselmo", Ano: 2024, Temas: []string{"capela", "festa"}, Consentimento: "", DuracaoMin: 26, Transcricao: false},
		},
	}
}

func demo() Analise {
	a, err := analisar(entradaDemo())
	if err != nil {
		panic(err)
	}
	return a
}

func textoDemo(a Analise) string {
	var b strings.Builder
	fmt.Fprintf(&b, "ARA 295 · Memória Coletiva — %s\n", a.Arquivo)
	fmt.Fprintf(&b, "Histórias: %d · narradores: %d · duração total: %d min\n", a.Total, a.Narradores, a.DuracaoTotalMin)
	fmt.Fprintf(&b, "Consentimento: públicas %d · restritas %d · só arquivo %d · sem registro %d\n",
		a.Publicas, a.Restritas, a.SomenteArquivo, a.SemConsentimento)
	fmt.Fprintf(&b, "Publicáveis %d%% · transcritas %d%% · completude do acervo %d%%\n",
		a.PublicaveisPct, a.TranscritasPct, a.CompletudePct)
	decadas := []string{}
	for _, d := range a.Decadas {
		decadas = append(decadas, fmt.Sprintf("%ds:%d", d.Decada, d.Total))
	}
	fmt.Fprintf(&b, "Linha do tempo: %s\n", strings.Join(decadas, " · "))
	temas := []string{}
	for _, t := range a.Temas {
		temas = append(temas, fmt.Sprintf("%s (%d)", t.Tema, t.Total))
	}
	fmt.Fprintf(&b, "Temas: %s\n", strings.Join(temas, ", "))
	for _, h := range a.Historias {
		cons := h.Consentimento
		if cons == "" {
			cons = "SEM REGISTRO"
		}
		fmt.Fprintf(&b, "  %d · %q — %s [%s] contato %s\n", h.Ano, h.Titulo, h.Narrador, cons, h.Contato)
	}
	for _, alerta := range a.Alertas {
		fmt.Fprintf(&b, "  ⚠ %s\n", alerta)
	}
	if a.TokenMascarado != "" {
		fmt.Fprintf(&b, "Token do arquivo (mascarado): %s\n", a.TokenMascarado)
	}
	return strings.TrimRight(b.String(), "\n")
}
