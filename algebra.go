// algebra.go — núcleo do ARA 124 Álgebra Amigável.
// Equações e funções sem trauma: reta f(x)=a·x+b, resolução passo a
// passo de equação do 1º grau, quadrática por Bhaskara com
// discriminante explicado, sistema 2×2 e tabela de valores.
// Só biblioteca padrão.
package main

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

const (
	versao         = "1.0.0"
	portaPadrao    = 1240
	dataReferencia = "2026-12-16"
)

var errAlgebra = errors.New("algebra")

func errof(formato string, args ...any) error {
	return fmt.Errorf("%w: %s", errAlgebra, fmt.Sprintf(formato, args...))
}

// fmtNum formata em pt-BR sem zeros à toa: 2,5 · -3 · 0,3333.
func fmtNum(n float64) string {
	if n == math.Trunc(n) && math.Abs(n) < 1e15 {
		return strconv.FormatInt(int64(n), 10)
	}
	texto := strconv.FormatFloat(n, 'f', 4, 64)
	texto = strings.TrimRight(texto, "0")
	texto = strings.TrimRight(texto, ".")
	return strings.Replace(texto, ".", ",", 1)
}

// termo monta "3x", "-x", "x", "5" com sinal opcional.
func termo(coeficiente float64, variavel string) string {
	if variavel == "" {
		return fmtNum(coeficiente)
	}
	switch coeficiente {
	case 1:
		return variavel
	case -1:
		return "-" + variavel
	default:
		return fmtNum(coeficiente) + variavel
	}
}

// expressaoLinear monta "3x + 2", "x - 5", "-2x" a partir de a e b.
func expressaoLinear(a, b float64) string {
	if a == 0 {
		return fmtNum(b)
	}
	texto := termo(a, "x")
	if b > 0 {
		texto += " + " + fmtNum(b)
	} else if b < 0 {
		texto += " - " + fmtNum(-b)
	}
	return texto
}

type Ponto struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

type Reta struct {
	A           float64  `json:"a"`
	B           float64  `json:"b"`
	Expressao   string   `json:"expressao"`
	Inclinacao  string   `json:"inclinacao"`
	Raiz        *float64 `json:"raiz"`
	InterceptoY float64  `json:"interceptoY"`
	Tabela      []Ponto  `json:"tabela"`
	Leitura     string   `json:"leitura"`
}

func analisarReta(a, b float64) (Reta, error) {
	if math.IsNaN(a) || math.IsNaN(b) || math.IsInf(a, 0) || math.IsInf(b, 0) {
		return Reta{}, errof("a e b precisam ser números finitos")
	}
	reta := Reta{A: a, B: b, Expressao: "f(x) = " + expressaoLinear(a, b), InterceptoY: b}
	switch {
	case a > 0:
		reta.Inclinacao = "crescente (sobe para a direita)"
	case a < 0:
		reta.Inclinacao = "decrescente (desce para a direita)"
	default:
		reta.Inclinacao = "constante (reta horizontal)"
	}
	if a != 0 {
		raiz := -b / a
		reta.Raiz = &raiz
	}
	for x := -3.0; x <= 3; x++ {
		reta.Tabela = append(reta.Tabela, Ponto{X: x, Y: a*x + b})
	}
	if a == 0 {
		reta.Leitura = fmt.Sprintf(
			"Sem x na conta, f(x) vale sempre %s: é uma reta horizontal. "+
				"O b é onde ela cruza o eixo y.", fmtNum(b))
	} else {
		reta.Leitura = fmt.Sprintf(
			"O a (%s) é a inclinação: a cada passo de 1 em x, f(x) muda %s. "+
				"O b (%s) é o ponto de partida, onde a reta cruza o eixo y. "+
				"A raiz %s é onde ela cruza o eixo x (f(x) = 0).",
			fmtNum(a), fmtNum(a), fmtNum(b), fmtNum(*reta.Raiz))
	}
	return reta, nil
}

type Equacao struct {
	Enunciado string   `json:"enunciado"`
	Passos    []string `json:"passos"`
	Solucao   *float64 `json:"solucao"`
	Tipo      string   `json:"tipo"` // unica | nenhuma | infinitas
	Leitura   string   `json:"leitura"`
}

// resolverLinear resolve a·x + b = c·x + d mostrando cada passo,
// como quem desmonta uma balança mantendo o equilíbrio.
func resolverLinear(a, b, c, d float64) (Equacao, error) {
	for _, v := range []float64{a, b, c, d} {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return Equacao{}, errof("coeficientes precisam ser números finitos")
		}
	}
	eq := Equacao{
		Enunciado: expressaoLinear(a, b) + " = " + expressaoLinear(c, d),
	}
	eq.Passos = append(eq.Passos, eq.Enunciado+"   ← a equação é uma balança: o que faz de um lado, faz do outro")
	coefX := a - c
	constante := d - b
	if c != 0 {
		eq.Passos = append(eq.Passos, fmt.Sprintf(
			"%s = %s   ← juntei os termos com x de um lado só (%s)",
			expressaoLinear(coefX, b), fmtNum(d), termo(-c, "x")+" dos dois lados"))
	}
	if b != 0 {
		eq.Passos = append(eq.Passos, fmt.Sprintf(
			"%s = %s   ← isolei o termo com x (%s dos dois lados)",
			termo(coefX, "x"), fmtNum(constante),
			map[bool]string{true: "-" + fmtNum(b), false: "+" + fmtNum(-b)}[b > 0]))
	}
	switch {
	case coefX != 0:
		solucao := constante / coefX
		if coefX != 1 {
			eq.Passos = append(eq.Passos, fmt.Sprintf(
				"x = %s ÷ %s   ← desfiz a multiplicação dividindo os dois lados",
				fmtNum(constante), fmtNum(coefX)))
		}
		eq.Passos = append(eq.Passos, "x = "+fmtNum(solucao))
		eq.Solucao = &solucao
		eq.Tipo = "unica"
		conferencia := a*solucao + b
		eq.Leitura = fmt.Sprintf(
			"Solução única: x = %s. Conferindo na equação original: "+
				"%s = %s. ✓ Equação não é adivinhação: é desfazer operações "+
				"na ordem inversa, mantendo a balança equilibrada.",
			fmtNum(solucao), fmtNum(conferencia), fmtNum(c*solucao+d))
	case constante == 0:
		eq.Tipo = "infinitas"
		eq.Passos = append(eq.Passos, "0 = 0   ← os dois lados são a mesma reta")
		eq.Leitura = "Infinitas soluções: os dois lados são a mesma expressão " +
			"disfarçada. Qualquer x funciona — as retas coincidem."
	default:
		eq.Tipo = "nenhuma"
		eq.Passos = append(eq.Passos, fmt.Sprintf(
			"0 = %s   ← contradição: nenhum x resolve", fmtNum(constante)))
		eq.Leitura = "Nenhuma solução: são retas paralelas distintas, que nunca " +
			"se encontram. O x some e sobra uma afirmação falsa."
	}
	return eq, nil
}

type Quadratica struct {
	Enunciado     string    `json:"enunciado"`
	Discriminante float64   `json:"discriminante"`
	Raizes        []float64 `json:"raizes"`
	Vertice       Ponto     `json:"vertice"`
	Passos        []string  `json:"passos"`
	Leitura       string    `json:"leitura"`
}

// resolverQuadratica resolve a·x² + b·x + c = 0 por Bhaskara,
// explicando o discriminante antes de sair calculando.
func resolverQuadratica(a, b, c float64) (Quadratica, error) {
	if a == 0 {
		return Quadratica{}, errof("a = 0 não é quadrática: vira equação do 1º grau")
	}
	for _, v := range []float64{a, b, c} {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return Quadratica{}, errof("coeficientes precisam ser números finitos")
		}
	}
	delta := b*b - 4*a*c
	enunciado := termo(a, "x²")
	if b != 0 {
		if b > 0 {
			enunciado += " + " + termo(b, "x")
		} else {
			enunciado += " - " + termo(-b, "x")
		}
	}
	if c > 0 {
		enunciado += " + " + fmtNum(c)
	} else if c < 0 {
		enunciado += " - " + fmtNum(-c)
	}
	enunciado += " = 0"
	quad := Quadratica{
		Enunciado:     enunciado,
		Discriminante: delta,
		Vertice:       Ponto{X: -b / (2 * a), Y: c - b*b/(4*a)},
	}
	quad.Passos = append(quad.Passos,
		enunciado,
		fmt.Sprintf("Δ = b² - 4ac = %s² - 4·%s·%s = %s",
			fmtNum(b), fmtNum(a), fmtNum(c), fmtNum(delta)))
	switch {
	case delta > 0:
		raizDelta := math.Sqrt(delta)
		r1 := (-b - raizDelta) / (2 * a)
		r2 := (-b + raizDelta) / (2 * a)
		quad.Raizes = []float64{r1, r2}
		quad.Passos = append(quad.Passos,
			fmt.Sprintf("x = (-b ± √Δ) ÷ 2a = (%s ± %s) ÷ %s",
				fmtNum(-b), fmtNum(raizDelta), fmtNum(2*a)),
			fmt.Sprintf("x₁ = %s   ·   x₂ = %s", fmtNum(r1), fmtNum(r2)))
		quad.Leitura = fmt.Sprintf(
			"Δ positivo (%s): a parábola cruza o eixo x em dois pontos, "+
				"x = %s e x = %s. O vértice (%s, %s) é o ponto mais %s dela.",
			fmtNum(delta), fmtNum(r1), fmtNum(r2),
			fmtNum(quad.Vertice.X), fmtNum(quad.Vertice.Y),
			map[bool]string{true: "baixo", false: "alto"}[a > 0])
	case delta == 0:
		r := -b / (2 * a)
		quad.Raizes = []float64{r}
		quad.Passos = append(quad.Passos,
			fmt.Sprintf("x = -b ÷ 2a = %s ÷ %s = %s", fmtNum(-b), fmtNum(2*a), fmtNum(r)))
		quad.Leitura = fmt.Sprintf(
			"Δ = 0: a parábola só encosta no eixo x, em x = %s (raiz dupla). "+
				"É o vértice dela tocando o chão.", fmtNum(r))
	default:
		quad.Raizes = []float64{}
		quad.Leitura = fmt.Sprintf(
			"Δ negativo (%s): a parábola nunca cruza o eixo x — não há raiz real. "+
				"O vértice (%s, %s) fica todo %s do eixo. Não é erro seu: é a resposta.",
			fmtNum(delta), fmtNum(quad.Vertice.X), fmtNum(quad.Vertice.Y),
			map[bool]string{true: "acima", false: "abaixo"}[a > 0])
	}
	return quad, nil
}

type Sistema struct {
	Enunciado string   `json:"enunciado"`
	X         *float64 `json:"x"`
	Y         *float64 `json:"y"`
	Tipo      string   `json:"tipo"`
	Passos    []string `json:"passos"`
	Leitura   string   `json:"leitura"`
}

// resolverSistema resolve a1·x + b1·y = c1 ; a2·x + b2·y = c2
// por eliminação (Cramer), mostrando o determinante.
func resolverSistema(a1, b1, c1, a2, b2, c2 float64) (Sistema, error) {
	for _, v := range []float64{a1, b1, c1, a2, b2, c2} {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return Sistema{}, errof("coeficientes precisam ser números finitos")
		}
	}
	linha := func(a, b, c float64) string {
		texto := termo(a, "x")
		if b > 0 {
			texto += " + " + termo(b, "y")
		} else if b < 0 {
			texto += " - " + termo(-b, "y")
		}
		return texto + " = " + fmtNum(c)
	}
	sis := Sistema{Enunciado: linha(a1, b1, c1) + "  ;  " + linha(a2, b2, c2)}
	det := a1*b2 - a2*b1
	sis.Passos = append(sis.Passos, sis.Enunciado,
		fmt.Sprintf("determinante = %s·%s - %s·%s = %s",
			fmtNum(a1), fmtNum(b2), fmtNum(a2), fmtNum(b1), fmtNum(det)))
	if det == 0 {
		if a1*c2 == a2*c1 && b1*c2 == b2*c1 {
			sis.Tipo = "infinitas"
			sis.Leitura = "Determinante zero e equações proporcionais: é a mesma reta " +
				"duas vezes — infinitas soluções."
		} else {
			sis.Tipo = "nenhuma"
			sis.Leitura = "Determinante zero: retas paralelas distintas, " +
				"nenhum ponto em comum — nenhuma solução."
		}
		return sis, nil
	}
	x := (c1*b2 - c2*b1) / det
	y := (a1*c2 - a2*c1) / det
	sis.X, sis.Y = &x, &y
	sis.Tipo = "unica"
	sis.Passos = append(sis.Passos,
		fmt.Sprintf("x = (%s·%s - %s·%s) ÷ %s = %s",
			fmtNum(c1), fmtNum(b2), fmtNum(c2), fmtNum(b1), fmtNum(det), fmtNum(x)),
		fmt.Sprintf("y = (%s·%s - %s·%s) ÷ %s = %s",
			fmtNum(a1), fmtNum(c2), fmtNum(a2), fmtNum(c1), fmtNum(det), fmtNum(y)))
	sis.Leitura = fmt.Sprintf(
		"As duas retas se cruzam em (%s, %s): é o único ponto que satisfaz "+
			"as duas equações ao mesmo tempo. Conferindo: %s = %s e %s = %s. ✓",
		fmtNum(x), fmtNum(y),
		fmtNum(a1*x+b1*y), fmtNum(c1), fmtNum(a2*x+b2*y), fmtNum(c2))
	return sis, nil
}
