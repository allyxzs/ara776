package main

// Gráfico SVG determinístico: tendas por estado na ronda de demonstração.

import "fmt"

func graficoSVG() string {
	r := resumoDemo()
	barras := []struct {
		rotulo string
		valor  int
		cor    string
	}{
		{"ativas", r.Ativos, "#2f9e44"},
		{"expirando", r.Expirando, "#f08c00"},
		{"expiradas", r.Expirados, "#e8590c"},
		{"órfãs", r.Orfaos, "#c92a2a"},
	}
	maximo := 1
	for _, b := range barras {
		if b.valor > maximo {
			maximo = b.valor
		}
	}
	s := "<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"760\" height=\"420\" viewBox=\"0 0 760 420\">\n"
	s += "<rect width=\"760\" height=\"420\" fill=\"#1b2a4a\"/>\n"
	s += "<rect y=\"330\" width=\"760\" height=\"90\" fill=\"#24402a\"/>\n"
	// estrelas fixas
	for i, x := range []int{60, 150, 260, 380, 500, 620, 700, 110, 450, 570} {
		s += fmt.Sprintf("<circle cx=\"%d\" cy=\"%d\" r=\"2\" fill=\"#ffe8a3\"/>\n", x, 30+(i*23)%70)
	}
	s += "<text x=\"40\" y=\"58\" font-family=\"Georgia,serif\" font-size=\"26\" fill=\"#ffe8a3\">ARA 776 · ronda do acampamento</text>\n"
	s += fmt.Sprintf("<text x=\"40\" y=\"86\" font-family=\"Georgia,serif\" font-size=\"15\" fill=\"#cfe3ff\">%d tendas · higiene %d/100 · economia potencial %s/dia</text>\n",
		r.Total, r.Score, reais(r.EconomiaDia))
	for i, b := range barras {
		y := 130 + i*52
		largura := int(float64(b.valor) / float64(maximo) * 300)
		if largura < 4 {
			largura = 4
		}
		s += fmt.Sprintf("<text x=\"40\" y=\"%d\" font-family=\"Georgia,serif\" font-size=\"16\" fill=\"#f1f3f5\">%s</text>\n", y+18, b.rotulo)
		s += fmt.Sprintf("<rect x=\"150\" y=\"%d\" width=\"%d\" height=\"24\" rx=\"4\" fill=\"%s\"/>\n", y, largura, b.cor)
		s += fmt.Sprintf("<text x=\"%d\" y=\"%d\" font-family=\"Georgia,serif\" font-size=\"16\" fill=\"#f1f3f5\">%d</text>\n", 160+largura, y+18, b.valor)
	}
	// tendas no gramado
	cores := []string{"#e8590c", "#1971c2", "#2f9e44", "#f08c00"}
	for i, c := range cores {
		x := 520 + i*58
		s += fmt.Sprintf("<path d=\"M%d 368 L%d 322 L%d 368 Z\" fill=\"%s\"/>\n", x, x+24, x+48, c)
		s += fmt.Sprintf("<path d=\"M%d 368 L%d 340 L%d 368 Z\" fill=\"#1b2a4a\"/>\n", x+16, x+24, x+32)
	}
	s += fmt.Sprintf("<text x=\"40\" y=\"392\" font-family=\"Georgia,serif\" font-size=\"14\" fill=\"#ffe8a3\">%s</text>\n", r.Veredito)
	s += "</svg>\n"
	return s
}
