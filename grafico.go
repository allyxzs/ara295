package main

import "fmt"

// Gráfico SVG determinístico (sépia/preto), gerado pelo próprio código.
func graficoSVG() string {
	a := demo()
	barras := []struct {
		rotulo string
		valor  int
	}{
		{"Histórias publicáveis", a.PublicaveisPct},
		{"Transcrições prontas", a.TranscritasPct},
		{"Completude do acervo", a.CompletudePct},
	}
	corpo := ""
	for i, barra := range barras {
		y := 78 + i*68
		w := barra.valor * 430 / 100
		corpo += fmt.Sprintf(
			"<text x=\"196\" y=\"%d\" fill=\"#f0e2cc\" font-size=\"15\" text-anchor=\"end\" font-family=\"sans-serif\">%s</text>"+
				"<rect x=\"210\" y=\"%d\" width=\"430\" height=\"30\" rx=\"15\" fill=\"#2e2114\"/>"+
				"<rect x=\"210\" y=\"%d\" width=\"%d\" height=\"30\" rx=\"15\" fill=\"url(#g)\"/>"+
				"<text x=\"%d\" y=\"%d\" fill=\"#e8c88a\" font-size=\"16\" font-weight=\"bold\" font-family=\"sans-serif\">%d</text>",
			y+22, barra.rotulo, y, y, w, 222+w, y+22, barra.valor)
	}
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="720" height="300" viewBox="0 0 720 300">
<defs><linearGradient id="g" x1="0" x2="1"><stop offset="0" stop-color="#a9742f"/><stop offset="1" stop-color="#e8c88a"/></linearGradient></defs>
<rect width="720" height="300" rx="24" fill="#120d08"/>
<text x="36" y="44" fill="#faf0dd" font-size="21" font-weight="bold" font-family="sans-serif">ARA 295 · Memória Coletiva — demo</text>
%s
<text x="36" y="278" fill="#c8ab7e" font-size="13" font-family="sans-serif">%d histórias · %d narradores · %d min de áudio</text>
</svg>
`, corpo, a.Total, a.Narradores, a.DuracaoTotalMin)
}
