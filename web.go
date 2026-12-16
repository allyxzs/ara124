// web.go — HTTP local do ARA 124, só em 127.0.0.1:1240.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

const limiteCorpo = 1024 * 1024

func responderJSON(w http.ResponseWriter, codigo int, dados any) {
	corpo, err := json.Marshal(dados)
	if err != nil {
		corpo = []byte(`{"ok":false,"erro":"erro interno"}`)
		codigo = http.StatusInternalServerError
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(codigo)
	_, _ = w.Write(corpo)
}

func responderErro(w http.ResponseWriter, codigo int, mensagem string) {
	responderJSON(w, codigo, map[string]any{"ok": false, "erro": mensagem})
}

type pedidoCalcular struct {
	Tipo    string             `json:"tipo"`
	Valores map[string]float64 `json:"valores"`
	// campos planos alternativos
	A  *float64 `json:"a"`
	B  *float64 `json:"b"`
	C  *float64 `json:"c"`
	D  *float64 `json:"d"`
	A1 *float64 `json:"a1"`
	B1 *float64 `json:"b1"`
	C1 *float64 `json:"c1"`
	A2 *float64 `json:"a2"`
	B2 *float64 `json:"b2"`
	C2 *float64 `json:"c2"`
}

func (p pedidoCalcular) valor(nome string, plano *float64, padrao float64) float64 {
	if plano != nil {
		return *plano
	}
	if v, ok := p.Valores[nome]; ok {
		return v
	}
	return padrao
}

func calcularPedido(p pedidoCalcular) (any, error) {
	switch p.Tipo {
	case "", "reta":
		return analisarReta(p.valor("a", p.A, 2.5), p.valor("b", p.B, 6))
	case "equacao":
		return resolverLinear(
			p.valor("a", p.A, 3), p.valor("b", p.B, 5),
			p.valor("c", p.C, 1), p.valor("d", p.D, 17))
	case "quadratica":
		return resolverQuadratica(
			p.valor("a", p.A, 1), p.valor("b", p.B, -5), p.valor("c", p.C, 6))
	case "sistema":
		return resolverSistema(
			p.valor("a1", p.A1, 1), p.valor("b1", p.B1, 1), p.valor("c1", p.C1, 10),
			p.valor("a2", p.A2, 2), p.valor("b2", p.B2, -1), p.valor("c2", p.C2, 5))
	default:
		return nil, errof("tipo desconhecido: %s (use reta, equacao, quadratica ou sistema)", p.Tipo)
	}
}

func novoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			responderErro(w, http.StatusNotFound, "rota não encontrada")
			return
		}
		if r.Method != http.MethodGet {
			responderErro(w, http.StatusMethodNotAllowed, "método não permitido")
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = io.WriteString(w, paginaHTML())
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			responderErro(w, http.StatusMethodNotAllowed, "método não permitido")
			return
		}
		responderJSON(w, http.StatusOK, map[string]any{
			"ok": true, "agente": "ara124", "nome": "Álgebra Amigável",
			"versao": versao, "porta": portaPadrao,
		})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			responderErro(w, http.StatusMethodNotAllowed, "método não permitido")
			return
		}
		responderJSON(w, http.StatusOK, map[string]any{"ok": true, "demo": executarDemo()})
	})
	mux.HandleFunc("/api/calcular", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			responderErro(w, http.StatusMethodNotAllowed, "use POST")
			return
		}
		var pedido pedidoCalcular
		decodificador := json.NewDecoder(io.LimitReader(r.Body, limiteCorpo))
		if err := decodificador.Decode(&pedido); err != nil {
			responderErro(w, http.StatusBadRequest, "corpo não é JSON válido")
			return
		}
		resultado, err := calcularPedido(pedido)
		if err != nil {
			responderErro(w, http.StatusBadRequest, err.Error())
			return
		}
		responderJSON(w, http.StatusOK, map[string]any{"ok": true, "resultado": resultado})
	})
	return mux
}

func servir(porta int) error {
	endereco := fmt.Sprintf("127.0.0.1:%d", porta)
	fmt.Printf("ARA 124 Álgebra Amigável em http://%s/ (só local)\n", endereco)
	return http.ListenAndServe(endereco, novoMux())
}
