// demo.go — demonstração determinística offline do ARA 124:
// o táxi que cobra bandeirada, a equação desmontada passo a passo,
// a parábola e o encontro de duas retas.
package main

import (
	"fmt"
	"strings"
)

type Demo struct {
	Agente         string     `json:"agente"`
	DataReferencia string     `json:"dataReferencia"`
	Contexto       string     `json:"contexto"`
	Reta           Reta       `json:"reta"`
	Equacao        Equacao    `json:"equacao"`
	Quadratica     Quadratica `json:"quadratica"`
	Sistema        Sistema    `json:"sistema"`
}

func executarDemo() Demo {
	reta, _ := analisarReta(2.5, 6)           // táxi: R$ 6 de bandeirada + R$ 2,50/km
	equacao, _ := resolverLinear(3, 5, 1, 17) // 3x + 5 = x + 17
	quadratica, _ := resolverQuadratica(1, -5, 6)
	sistema, _ := resolverSistema(1, 1, 10, 2, -1, 5)
	return Demo{
		Agente:         "ara124",
		DataReferencia: dataReferencia,
		Contexto:       "Táxi fictício: bandeirada de R$ 6 + R$ 2,50 por km",
		Reta:           reta,
		Equacao:        equacao,
		Quadratica:     quadratica,
		Sistema:        sistema,
	}
}

func relatorioDemo(demo Demo) string {
	var b strings.Builder
	fmt.Fprintf(&b, "ARA 124 · Álgebra Amigável — demo de %s\n\n", demo.DataReferencia)
	fmt.Fprintf(&b, "▸ A função do táxi — %s\n", demo.Contexto)
	fmt.Fprintf(&b, "  %s   (%s)\n", demo.Reta.Expressao, demo.Reta.Inclinacao)
	partes := make([]string, len(demo.Reta.Tabela))
	for i, p := range demo.Reta.Tabela {
		partes[i] = fmt.Sprintf("f(%s)=%s", fmtNum(p.X), fmtNum(p.Y))
	}
	fmt.Fprintf(&b, "  tabela: %s\n", strings.Join(partes, " · "))
	fmt.Fprintf(&b, "  %s\n\n", demo.Reta.Leitura)

	b.WriteString("▸ Equação do 1º grau, passo a passo (a balança)\n")
	for _, passo := range demo.Equacao.Passos {
		fmt.Fprintf(&b, "  %s\n", passo)
	}
	fmt.Fprintf(&b, "  %s\n\n", demo.Equacao.Leitura)

	b.WriteString("▸ Quadrática por Bhaskara, sem decorar no escuro\n")
	for _, passo := range demo.Quadratica.Passos {
		fmt.Fprintf(&b, "  %s\n", passo)
	}
	fmt.Fprintf(&b, "  %s\n\n", demo.Quadratica.Leitura)

	b.WriteString("▸ Sistema: onde duas retas se encontram\n")
	for _, passo := range demo.Sistema.Passos {
		fmt.Fprintf(&b, "  %s\n", passo)
	}
	fmt.Fprintf(&b, "  %s\n", demo.Sistema.Leitura)
	return b.String()
}
