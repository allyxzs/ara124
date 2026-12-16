# Changelog

## 1.0.0 — 2026-12-16

- Lançamento do ARA 124 Álgebra Amigável (família 1xx Fundamentos & Aprendizado).
- Núcleo: reta f(x)=a·x+b (inclinação, raiz, intercepto, tabela de valores),
  equação do 1º grau resolvida passo a passo como balança (solução única,
  nenhuma ou infinitas), quadrática por Bhaskara com discriminante e
  vértice explicados, sistema 2×2 por determinante como encontro de retas.
- CLI `demo`, `calcular` (JSON), `reta`, `equacao`, `quadratica`,
  `sistema`, `grafico`, `serve`, `--version`.
- Painel web local em 127.0.0.1:1240: escuro índigo, vidro, neon azul,
  gráfico da função como herói, sliders a/b redesenhando a reta ao vivo
  e resolvedor de equação passo a passo.
- API JSON: `GET /api/health`, `GET /api/demo`, `POST /api/calcular`.
- Go só com a biblioteca padrão, zero dependências.
