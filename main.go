// main.go — CLI do ARA 124 Álgebra Amigável.
//
//	bin/ara124 demo [--json]
//	bin/ara124 calcular exemplo/equacao.json [--json]
//	bin/ara124 reta 2.5 6 · equacao 3 5 1 17 · quadratica 1 -5 6
//	bin/ara124 sistema 1 1 10 2 -1 5
//	bin/ara124 grafico [arquivo.svg]
//	bin/ara124 serve [--porta 1240]
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func ajuda() string {
	return fmt.Sprintf(`ARA 124 · Álgebra Amigável %s
Equações e funções sem trauma: a balança, não a decoreba.

Reta f(x)=a·x+b (inclinação, raiz, tabela), equação do 1º grau
desmontada passo a passo, quadrática por Bhaskara com o discriminante
explicado e sistema 2×2 como encontro de duas retas. Tudo local e
privado, só biblioteca padrão.

Uso:
  ./bin/ara124 demo                        demonstração offline (o táxi e a balança)
  ./bin/ara124 demo --json                 a mesma demo em JSON
  ./bin/ara124 calcular exemplo/equacao.json
  ./bin/ara124 reta 2.5 6                  f(x) = 2,5x + 6 analisada
  ./bin/ara124 equacao 3 5 1 17            resolve 3x + 5 = x + 17 passo a passo
  ./bin/ara124 quadratica 1 -5 6           resolve x² - 5x + 6 = 0
  ./bin/ara124 sistema 1 1 10 2 -1 5       x + y = 10 ; 2x - y = 5
  ./bin/ara124 grafico                     imprime assets/grafico.svg
  ./bin/ara124 grafico arq.svg             grava o gráfico em arq.svg
  ./bin/ara124 serve                       laboratório em http://127.0.0.1:%d/
  ./bin/ara124 --version                   versão
  ./bin/ara124 help                        esta ajuda

O arquivo de exemplo é JSON: {"tipo":"equacao","a":3,"b":5,"c":1,"d":17}
(tipos: reta, equacao, quadratica, sistema).
`, versao, portaPadrao)
}

func numero(args []string, indice int, nome string) (float64, error) {
	if indice >= len(args) {
		return 0, errof("faltou o valor de %s", nome)
	}
	valor, err := strconv.ParseFloat(strings.Replace(args[indice], ",", ".", 1), 64)
	if err != nil {
		return 0, errof("%s precisa ser um número", nome)
	}
	return valor, nil
}

func numeros(args []string, nomes ...string) ([]float64, error) {
	valores := make([]float64, len(nomes))
	for i, nome := range nomes {
		valor, err := numero(args, i, nome)
		if err != nil {
			return nil, err
		}
		valores[i] = valor
	}
	return valores, nil
}

func imprimirResultado(resultado any, jsonSaida bool) {
	if jsonSaida {
		corpo, _ := json.MarshalIndent(map[string]any{"ok": true, "resultado": resultado}, "", "  ")
		fmt.Println(string(corpo))
		return
	}
	switch r := resultado.(type) {
	case Reta:
		fmt.Println(r.Expressao, "("+r.Inclinacao+")")
		partes := make([]string, len(r.Tabela))
		for i, p := range r.Tabela {
			partes[i] = fmt.Sprintf("f(%s)=%s", fmtNum(p.X), fmtNum(p.Y))
		}
		fmt.Println("tabela:", strings.Join(partes, " · "))
		fmt.Println(r.Leitura)
	case Equacao:
		for _, passo := range r.Passos {
			fmt.Println(passo)
		}
		fmt.Println(r.Leitura)
	case Quadratica:
		for _, passo := range r.Passos {
			fmt.Println(passo)
		}
		fmt.Println(r.Leitura)
	case Sistema:
		for _, passo := range r.Passos {
			fmt.Println(passo)
		}
		fmt.Println(r.Leitura)
	}
}

func executar(args []string) error {
	comando := "help"
	var resto []string
	if len(args) > 0 {
		comando, resto = args[0], args[1:]
	}
	jsonSaida := false
	var posicionais []string
	for _, arg := range resto {
		if arg == "--json" {
			jsonSaida = true
		} else if !strings.HasPrefix(arg, "--") {
			posicionais = append(posicionais, arg)
		}
	}
	switch comando {
	case "help", "--help", "-h":
		fmt.Print(ajuda())
		return nil
	case "--version", "-v", "version":
		fmt.Println("ara124", versao)
		return nil
	case "demo":
		demo := executarDemo()
		if jsonSaida {
			corpo, _ := json.MarshalIndent(map[string]any{"ok": true, "demo": demo}, "", "  ")
			fmt.Println(string(corpo))
		} else {
			fmt.Print(relatorioDemo(demo))
		}
		return nil
	case "grafico":
		svg := gerarGrafico()
		if len(posicionais) > 0 {
			return os.WriteFile(posicionais[0], []byte(svg), 0o644)
		}
		fmt.Print(svg)
		return nil
	case "serve":
		porta := portaPadrao
		for i, arg := range resto {
			if arg == "--porta" && i+1 < len(resto) {
				valor, err := strconv.Atoi(resto[i+1])
				if err != nil || valor < 1 || valor > 65535 {
					return errof("porta inválida: %s", resto[i+1])
				}
				porta = valor
			}
		}
		return servir(porta)
	case "calcular":
		if len(posicionais) == 0 {
			return errof("uso: calcular <equacao.json>")
		}
		conteudo, err := os.ReadFile(posicionais[0])
		if err != nil {
			return errof("não consegui ler %s", posicionais[0])
		}
		var pedido pedidoCalcular
		if err := json.Unmarshal(conteudo, &pedido); err != nil {
			return errof("não consegui ler JSON de %s", posicionais[0])
		}
		resultado, err := calcularPedido(pedido)
		if err != nil {
			return err
		}
		imprimirResultado(resultado, jsonSaida)
		return nil
	case "reta":
		v, err := numeros(posicionais, "a", "b")
		if err != nil {
			return err
		}
		resultado, err := analisarReta(v[0], v[1])
		if err != nil {
			return err
		}
		imprimirResultado(resultado, jsonSaida)
		return nil
	case "equacao":
		v, err := numeros(posicionais, "a", "b", "c", "d")
		if err != nil {
			return err
		}
		resultado, err := resolverLinear(v[0], v[1], v[2], v[3])
		if err != nil {
			return err
		}
		imprimirResultado(resultado, jsonSaida)
		return nil
	case "quadratica":
		v, err := numeros(posicionais, "a", "b", "c")
		if err != nil {
			return err
		}
		resultado, err := resolverQuadratica(v[0], v[1], v[2])
		if err != nil {
			return err
		}
		imprimirResultado(resultado, jsonSaida)
		return nil
	case "sistema":
		v, err := numeros(posicionais, "a1", "b1", "c1", "a2", "b2", "c2")
		if err != nil {
			return err
		}
		resultado, err := resolverSistema(v[0], v[1], v[2], v[3], v[4], v[5])
		if err != nil {
			return err
		}
		imprimirResultado(resultado, jsonSaida)
		return nil
	default:
		return errof("comando desconhecido: %s\n\n%s", comando, ajuda())
	}
}

func main() {
	if err := executar(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}
