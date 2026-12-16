// grafico.go — SVG determinístico gerado pelo próprio código:
// a reta do táxi f(x)=2,5x+6 e a parábola x²-5x+6 no mesmo plano,
// com raiz, intercepto e vértice marcados.
package main

import (
	"fmt"
	"math"
	"strings"
)

func gerarGrafico() string {
	demo := executarDemo()
	const largura, altura = 880, 460
	const margemEsq, margemDir, margemTopo, margemBase = 64, 32, 78, 56
	plotL := float64(largura - margemEsq - margemDir)
	plotA := float64(altura - margemTopo - margemBase)
	xMin, xMax := -4.0, 8.0
	yMin, yMax := -6.0, 30.0
	xDe := func(x float64) float64 { return margemEsq + (x-xMin)/(xMax-xMin)*plotL }
	yDe := func(y float64) float64 { return margemTopo + (yMax-y)/(yMax-yMin)*plotA }

	var b strings.Builder
	fmt.Fprintf(&b, "<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"%d\" height=\"%d\" viewBox=\"0 0 %d %d\" role=\"img\">\n",
		largura, altura, largura, altura)
	b.WriteString("<defs><linearGradient id=\"fundo\" x1=\"0\" y1=\"0\" x2=\"1\" y2=\"1\">" +
		"<stop offset=\"0\" stop-color=\"#0d1030\"/><stop offset=\"1\" stop-color=\"#1e1b4b\"/></linearGradient>" +
		"<linearGradient id=\"reta\" x1=\"0\" y1=\"0\" x2=\"1\" y2=\"0\">" +
		"<stop offset=\"0\" stop-color=\"#60a5fa\"/><stop offset=\"1\" stop-color=\"#38bdf8\"/></linearGradient></defs>\n")
	fmt.Fprintf(&b, "<rect width=\"%d\" height=\"%d\" rx=\"18\" fill=\"url(#fundo)\"/>\n", largura, altura)
	b.WriteString("<text x=\"64\" y=\"40\" font-family=\"DejaVu Sans, sans-serif\" font-size=\"24\" " +
		"font-weight=\"bold\" fill=\"#eef2ff\">ARA 124 · a reta do táxi e a parábola</text>\n")
	fmt.Fprintf(&b, "<text x=\"64\" y=\"64\" font-family=\"DejaVu Sans, sans-serif\" font-size=\"14\" "+
		"fill=\"#a5b4fc\">f(x) = 2,5x + 6 (bandeirada + km) · x² - 5x + 6 (raízes 2 e 3) · demo de %s</text>\n",
		dataReferencia)

	// grade e eixos
	for gx := math.Ceil(xMin); gx <= xMax; gx++ {
		cor := "#2a2f5e"
		if gx == 0 {
			cor = "#6366f1"
		}
		fmt.Fprintf(&b, "<line x1=\"%.1f\" y1=\"%d\" x2=\"%.1f\" y2=\"%.1f\" stroke=\"%s\" stroke-width=\"1\"/>\n",
			xDe(gx), margemTopo, xDe(gx), yDe(yMin), cor)
		fmt.Fprintf(&b, "<text x=\"%.1f\" y=\"%d\" text-anchor=\"middle\" font-family=\"DejaVu Sans, sans-serif\" "+
			"font-size=\"12\" fill=\"#a5b4fc\">%s</text>\n", xDe(gx), altura-32, fmtNum(gx))
	}
	for gy := -5.0; gy <= 30; gy += 5 {
		cor := "#2a2f5e"
		if gy == 0 {
			cor = "#6366f1"
		}
		fmt.Fprintf(&b, "<line x1=\"%d\" y1=\"%.1f\" x2=\"%d\" y2=\"%.1f\" stroke=\"%s\" stroke-width=\"1\"/>\n",
			margemEsq, yDe(gy), largura-margemDir, yDe(gy), cor)
		fmt.Fprintf(&b, "<text x=\"%d\" y=\"%.1f\" text-anchor=\"end\" font-family=\"DejaVu Sans, sans-serif\" "+
			"font-size=\"12\" fill=\"#a5b4fc\">%s</text>\n", margemEsq-8, yDe(gy)+4, fmtNum(gy))
	}

	// parábola x²-5x+6
	var caminho strings.Builder
	for i := 0; i <= 96; i++ {
		x := xMin + (xMax-xMin)*float64(i)/96
		y := x*x - 5*x + 6
		if y > yMax+2 {
			continue
		}
		verbo := "L"
		if caminho.Len() == 0 {
			verbo = "M"
		}
		fmt.Fprintf(&caminho, "%s%.1f,%.1f ", verbo, xDe(x), yDe(math.Min(y, yMax)))
	}
	fmt.Fprintf(&b, "<path d=\"%s\" fill=\"none\" stroke=\"#f472b6\" stroke-width=\"3.5\" stroke-linejoin=\"round\"/>\n",
		strings.TrimSpace(caminho.String()))

	// reta do táxi
	a, bb := demo.Reta.A, demo.Reta.B
	fmt.Fprintf(&b, "<line x1=\"%.1f\" y1=\"%.1f\" x2=\"%.1f\" y2=\"%.1f\" stroke=\"url(#reta)\" stroke-width=\"4\" stroke-linecap=\"round\"/>\n",
		xDe(xMin), yDe(a*xMin+bb), xDe(7.2), yDe(a*7.2+bb))

	marcador := func(x, y float64, cor, rotulo string, dy float64) {
		fmt.Fprintf(&b, "<circle cx=\"%.1f\" cy=\"%.1f\" r=\"6\" fill=\"%s\" stroke=\"#0d1030\" stroke-width=\"2\"/>\n",
			xDe(x), yDe(y), cor)
		fmt.Fprintf(&b, "<text x=\"%.1f\" y=\"%.1f\" font-family=\"DejaVu Sans, sans-serif\" font-size=\"14\" "+
			"font-weight=\"bold\" fill=\"%s\">%s</text>\n", xDe(x)+10, yDe(y)+dy, cor, rotulo)
	}
	marcador(0, 6, "#38bdf8", "bandeirada (0, 6)", -8)
	marcador(-2.4, 0, "#38bdf8", "raiz -2,4", 20)
	marcador(2, 0, "#f472b6", "raiz 2", 20)
	marcador(3, 0, "#f472b6", "raiz 3", 20)
	marcador(2.5, -0.25, "#a3e635", "vértice (2,5; -0,25)", 24)
	b.WriteString("</svg>\n")
	return b.String()
}
