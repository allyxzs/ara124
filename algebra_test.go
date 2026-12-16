package main

import (
	"math"
	"strings"
	"testing"
)

func perto(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestRetaDoTaxi(t *testing.T) {
	reta, err := analisarReta(2.5, 6)
	if err != nil {
		t.Fatal(err)
	}
	if reta.Expressao != "f(x) = 2,5x + 6" {
		t.Errorf("expressão inesperada: %s", reta.Expressao)
	}
	if reta.Raiz == nil || !perto(*reta.Raiz, -2.4) {
		t.Errorf("raiz esperada -2,4, veio %v", reta.Raiz)
	}
	if !strings.Contains(reta.Inclinacao, "crescente") {
		t.Errorf("inclinação inesperada: %s", reta.Inclinacao)
	}
	if len(reta.Tabela) != 7 || !perto(reta.Tabela[3].Y, 6) {
		t.Errorf("tabela inesperada: %+v", reta.Tabela)
	}
}

func TestRetaConstanteEDecrescente(t *testing.T) {
	constante, _ := analisarReta(0, 4)
	if constante.Raiz != nil {
		t.Error("reta constante não tem raiz")
	}
	decrescente, _ := analisarReta(-2, 1)
	if !strings.Contains(decrescente.Inclinacao, "decrescente") {
		t.Errorf("inclinação inesperada: %s", decrescente.Inclinacao)
	}
	if decrescente.Expressao != "f(x) = -2x + 1" {
		t.Errorf("expressão inesperada: %s", decrescente.Expressao)
	}
}

func TestEquacaoPassoAPasso(t *testing.T) {
	eq, err := resolverLinear(3, 5, 1, 17)
	if err != nil {
		t.Fatal(err)
	}
	if eq.Tipo != "unica" || eq.Solucao == nil || !perto(*eq.Solucao, 6) {
		t.Errorf("solução esperada x=6, veio %+v", eq)
	}
	// conferência: 3·6+5 = 23 = 6+17
	if !strings.Contains(eq.Leitura, "23 = 23") {
		t.Errorf("leitura sem conferência: %s", eq.Leitura)
	}
	if len(eq.Passos) < 4 {
		t.Errorf("passos de menos: %v", eq.Passos)
	}
}

func TestEquacaoSemSolucaoEInfinitas(t *testing.T) {
	nenhuma, _ := resolverLinear(2, 1, 2, 5)
	if nenhuma.Tipo != "nenhuma" || nenhuma.Solucao != nil {
		t.Errorf("esperava nenhuma solução, veio %+v", nenhuma)
	}
	infinitas, _ := resolverLinear(2, 1, 2, 1)
	if infinitas.Tipo != "infinitas" {
		t.Errorf("esperava infinitas, veio %+v", infinitas)
	}
}

func TestQuadraticaDuasRaizes(t *testing.T) {
	quad, err := resolverQuadratica(1, -5, 6)
	if err != nil {
		t.Fatal(err)
	}
	if !perto(quad.Discriminante, 1) || len(quad.Raizes) != 2 ||
		!perto(quad.Raizes[0], 2) || !perto(quad.Raizes[1], 3) {
		t.Errorf("raízes esperadas 2 e 3, veio %+v", quad)
	}
	if !perto(quad.Vertice.X, 2.5) || !perto(quad.Vertice.Y, -0.25) {
		t.Errorf("vértice inesperado: %+v", quad.Vertice)
	}
	if quad.Enunciado != "x² - 5x + 6 = 0" {
		t.Errorf("enunciado inesperado: %s", quad.Enunciado)
	}
}

func TestQuadraticaDeltaZeroENegativo(t *testing.T) {
	dupla, _ := resolverQuadratica(1, -4, 4)
	if len(dupla.Raizes) != 1 || !perto(dupla.Raizes[0], 2) {
		t.Errorf("raiz dupla esperada 2, veio %+v", dupla)
	}
	sem, _ := resolverQuadratica(1, 0, 4)
	if len(sem.Raizes) != 0 || !strings.Contains(sem.Leitura, "não há raiz real") {
		t.Errorf("esperava sem raiz real, veio %+v", sem)
	}
	if _, err := resolverQuadratica(0, 1, 1); err == nil {
		t.Error("a=0 deveria ser recusado")
	}
}

func TestSistemaEncontroDeRetas(t *testing.T) {
	sis, err := resolverSistema(1, 1, 10, 2, -1, 5)
	if err != nil {
		t.Fatal(err)
	}
	if sis.Tipo != "unica" || sis.X == nil || sis.Y == nil ||
		!perto(*sis.X, 5) || !perto(*sis.Y, 5) {
		t.Errorf("encontro esperado (5,5), veio %+v", sis)
	}
	paralelo, _ := resolverSistema(1, 1, 10, 2, 2, 5)
	if paralelo.Tipo != "nenhuma" {
		t.Errorf("esperava nenhuma, veio %+v", paralelo)
	}
	mesma, _ := resolverSistema(1, 1, 10, 2, 2, 20)
	if mesma.Tipo != "infinitas" {
		t.Errorf("esperava infinitas, veio %+v", mesma)
	}
}

func TestFormatacaoPtBr(t *testing.T) {
	casos := map[float64]string{2.5: "2,5", -3: "-3", 0: "0", 1.0 / 3: "0,3333"}
	for entrada, esperado := range casos {
		if obtido := fmtNum(entrada); obtido != esperado {
			t.Errorf("fmtNum(%v) = %s, esperado %s", entrada, obtido, esperado)
		}
	}
	if expressaoLinear(1, -5) != "x - 5" {
		t.Errorf("expressão inesperada: %s", expressaoLinear(1, -5))
	}
}
