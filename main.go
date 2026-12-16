package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func main() {
	cmd := "ajuda"
	if len(os.Args) > 1 {
		cmd = os.Args[1]
	}
	switch cmd {
	case "--version", "versao":
		fmt.Println("ara295 1.0.0")
	case "demo":
		fmt.Println(textoDemo(demo()))
	case "analisar":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "uso: ara295 analisar <arquivo.json>")
			os.Exit(2)
		}
		dados, err := os.ReadFile(os.Args[2])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		var e Entrada
		if err := json.Unmarshal(dados, &e); err != nil {
			fmt.Fprintln(os.Stderr, "JSON inválido:", err)
			os.Exit(2)
		}
		a, err := analisar(e)
		if err != nil {
			fmt.Fprintln(os.Stderr, "entrada inválida:", err)
			os.Exit(2)
		}
		fmt.Println(textoDemo(a))
	case "grafico":
		fmt.Print(graficoSVG())
	case "serve":
		if err := servir(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Println("ARA 295 · Memória Coletiva\nuso: ara295 <demo|analisar arquivo.json|grafico|serve|--version>")
	}
}
