package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestDemoDeterministica(t *testing.T) {
	d1, d2 := executarDemo(), executarDemo()
	if relatorioDemo(d1) != relatorioDemo(d2) {
		t.Error("demo não é determinística")
	}
	texto := relatorioDemo(d1)
	for _, trecho := range []string{"táxi", "balança", "Bhaskara", "x = 6"} {
		if !strings.Contains(texto, trecho) {
			t.Errorf("relatório sem %q", trecho)
		}
	}
}

func TestGraficoDeterministicoEBateComAssets(t *testing.T) {
	svg := gerarGrafico()
	if svg != gerarGrafico() {
		t.Error("grafico não é determinístico")
	}
	if !strings.HasPrefix(svg, "<svg ") || !strings.Contains(svg, "vértice") {
		t.Error("grafico inesperado")
	}
	emDisco, err := os.ReadFile("assets/grafico.svg")
	if err != nil {
		t.Fatal(err)
	}
	if svg != string(emDisco) {
		t.Error("grafico difere de assets/grafico.svg")
	}
}

func TestPaginaTemSliders(t *testing.T) {
	html := paginaHTML()
	for _, trecho := range []string{"Álgebra", `id="a"`, `id="b"`, `id="resolver"`, "1240"} {
		if !strings.Contains(html, trecho) {
			t.Errorf("página sem %q", trecho)
		}
	}
	if portaPadrao != 1240 {
		t.Errorf("porta padrão inesperada: %d", portaPadrao)
	}
}

func TestServidorHealthDemoPostEPagina(t *testing.T) {
	servidor := httptest.NewServer(novoMux())
	defer servidor.Close()

	resposta, err := http.Get(servidor.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	var saude map[string]any
	_ = json.NewDecoder(resposta.Body).Decode(&saude)
	resposta.Body.Close()
	if saude["ok"] != true || saude["agente"] != "ara124" || saude["porta"] != float64(1240) {
		t.Errorf("health inesperado: %v", saude)
	}

	resposta, err = http.Get(servidor.URL + "/api/demo")
	if err != nil {
		t.Fatal(err)
	}
	corpo, _ := io.ReadAll(resposta.Body)
	resposta.Body.Close()
	if !strings.Contains(string(corpo), `"agente":"ara124"`) {
		t.Errorf("demo inesperada: %s", corpo)
	}

	resposta, err = http.Post(servidor.URL+"/api/calcular", "application/json",
		strings.NewReader(`{"tipo":"equacao","a":3,"b":5,"c":1,"d":17}`))
	if err != nil {
		t.Fatal(err)
	}
	corpo, _ = io.ReadAll(resposta.Body)
	resposta.Body.Close()
	if resposta.StatusCode != http.StatusOK || !strings.Contains(string(corpo), `"solucao":6`) {
		t.Errorf("POST inesperado (%d): %s", resposta.StatusCode, corpo)
	}

	resposta, err = http.Post(servidor.URL+"/api/calcular", "application/json",
		strings.NewReader(`{"tipo":"magia"}`))
	if err != nil {
		t.Fatal(err)
	}
	resposta.Body.Close()
	if resposta.StatusCode != http.StatusBadRequest {
		t.Errorf("tipo inválido deveria ser 400, veio %d", resposta.StatusCode)
	}

	resposta, err = http.Get(servidor.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	corpo, _ = io.ReadAll(resposta.Body)
	resposta.Body.Close()
	if !strings.Contains(string(corpo), "Amigável") {
		t.Error("página inesperada")
	}

	resposta, err = http.Get(servidor.URL + "/nada")
	if err != nil {
		t.Fatal(err)
	}
	resposta.Body.Close()
	if resposta.StatusCode != http.StatusNotFound {
		t.Errorf("rota desconhecida deveria ser 404, veio %d", resposta.StatusCode)
	}
}

func TestCliCalcularExemplo(t *testing.T) {
	if err := executar([]string{"calcular", "exemplo/equacao.json"}); err != nil {
		t.Errorf("calcular no exemplo falhou: %v", err)
	}
	if err := executar([]string{"explodir"}); err == nil {
		t.Error("comando desconhecido deveria falhar")
	}
}
