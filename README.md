<p align="center"><img src="assets/demo.gif" alt="ARA 124 em ação: a inclinação muda e a reta gira no plano" width="880"></p>

<p align="center"><img src="assets/logo.svg" alt="Logo do ARA 124" width="96"></p>

# ARA 124 · Álgebra Amigável

> **Equações e funções sem trauma: a balança, não a decoreba.**

O táxi cobra bandeirada mais preço por km — isso é uma função do 1º grau.
A equação é uma balança que se desmonta desfazendo operações. Bhaskara
deixa de ser fórmula mágica quando o discriminante conta antes quantas
raízes existem. Este agente mostra tudo isso com gráfico, tabela e
passo a passo comentado.

Família **1xx Fundamentos & Aprendizado** dos agentes ARA. Local e
privado: roda só na sua máquina, em `127.0.0.1:1240`, sem rede externa,
sem telemetria, Go só com a biblioteca padrão (zero dependências).

## O que ele faz

- **Reta f(x) = a·x + b analisada**: inclinação, raiz, intercepto no
  eixo y, comportamento (crescente/decrescente/constante) e tabela de
  valores — com a leitura do que cada letra significa.
- **Equação do 1º grau passo a passo** (a·x + b = c·x + d): cada passo
  anotado com o porquê, conferência no final, e os casos de nenhuma ou
  infinitas soluções explicados como retas paralelas/coincidentes.
- **Quadrática por Bhaskara**: discriminante primeiro (Δ > 0, = 0 ou
  < 0 decide quantas raízes há), raízes, vértice e leitura da parábola.
- **Sistema 2×2** como encontro de duas retas, com determinante e
  conferência nas duas equações.
- **Laboratório interativo**: sliders a/b redesenham a reta no plano
  cartesiano ao vivo (raiz rosa, intercepto lima) e o resolvedor
  desmonta a equação que você montar.

## Demonstração (saída real, determinística)

```text
ARA 124 · Álgebra Amigável — demo de 2026-12-16

▸ A função do táxi — Táxi fictício: bandeirada de R$ 6 + R$ 2,50 por km
  f(x) = 2,5x + 6   (crescente (sobe para a direita))
  tabela: f(-3)=-1,5 · f(-2)=1 · f(-1)=3,5 · f(0)=6 · f(1)=8,5 · f(2)=11 · f(3)=13,5
  O a (2,5) é a inclinação: a cada passo de 1 em x, f(x) muda 2,5. O b (6) é o ponto de partida, onde a reta cruza o eixo y. A raiz -2,4 é onde ela cruza o eixo x (f(x) = 0).

▸ Equação do 1º grau, passo a passo (a balança)
  3x + 5 = x + 17   ← a equação é uma balança: o que faz de um lado, faz do outro
  2x + 5 = 17   ← juntei os termos com x de um lado só (-x dos dois lados)
  2x = 12   ← isolei o termo com x (-5 dos dois lados)
  x = 12 ÷ 2   ← desfiz a multiplicação dividindo os dois lados
  x = 6
  Solução única: x = 6. Conferindo na equação original: 23 = 23. ✓ Equação não é adivinhação: é desfazer operações na ordem inversa, mantendo a balança equilibrada.

▸ Quadrática por Bhaskara, sem decorar no escuro
  x² - 5x + 6 = 0
  Δ = b² - 4ac = -5² - 4·1·6 = 1
  x = (-b ± √Δ) ÷ 2a = (5 ± 1) ÷ 2
  x₁ = 2   ·   x₂ = 3
  Δ positivo (1): a parábola cruza o eixo x em dois pontos, x = 2 e x = 3. O vértice (2,5, -0,25) é o ponto mais baixo dela.

▸ Sistema: onde duas retas se encontram
  x + y = 10  ;  2x - y = 5
  determinante = 1·-1 - 2·1 = -3
  x = (10·-1 - 5·1) ÷ -3 = 5
  y = (1·5 - 2·10) ÷ -3 = 5
  As duas retas se cruzam em (5, 5): é o único ponto que satisfaz as duas equações ao mesmo tempo. Conferindo: 10 = 10 e 5 = 5. ✓
```

## Painel web

![Print do painel do ARA 124](assets/print.png)

Escuro índigo, vidro, neon azul, o gráfico da função como herói.
Arraste a inclinação e o ponto de partida, veja a raiz andar pelo eixo
x e a tabela se refazer. Suba com `./bin/ara124 serve` e abra
http://127.0.0.1:1240/.

## Gráfico gerado pelo próprio código

![A reta do táxi e a parábola no mesmo plano](assets/grafico.svg)

`assets/grafico.svg` é gerado pelo comando `grafico`, byte a byte
determinístico (o `make check` confere com `diff`).

## Como rodar

Requer Go 1.22+. Sem baixar dependência nenhuma:

```bash
./bin/ara124 demo                          # demonstração offline
./bin/ara124 demo --json                   # a mesma demo em JSON
./bin/ara124 calcular exemplo/equacao.json # problema descrito em JSON
./bin/ara124 reta 2.5 6                    # f(x) = 2,5x + 6 analisada
./bin/ara124 equacao 3 5 1 17              # 3x + 5 = x + 17 passo a passo
./bin/ara124 quadratica 1 -5 6             # x² - 5x + 6 = 0
./bin/ara124 sistema 1 1 10 2 -1 5         # x + y = 10 ; 2x - y = 5
./bin/ara124 grafico > assets/grafico.svg
./bin/ara124 serve                         # laboratório em 127.0.0.1:1240
./bin/ara124 --version
make test                                  # suíte de testes
make check                                 # testes + gráfico + demo + exemplo
```

## API JSON (só local)

| Rota | Método | O que devolve |
| --- | --- | --- |
| `/api/health` | GET | `{"ok":true,"agente":"ara124","porta":1240,...}` |
| `/api/demo` | GET | demo completa (táxi, equação, quadrática, sistema) |
| `/api/calcular` | POST | `{"tipo":"equacao","a":3,"b":5,"c":1,"d":17}` → passos e solução |

Tipos aceitos: `reta` (a, b), `equacao` (a, b, c, d), `quadratica`
(a, b, c), `sistema` (a1, b1, c1, a2, b2, c2).

## Testes

```bash
go vet ./... && go test ./... -count=1
```

Cobrem o núcleo (reta, equação e seus três casos, Bhaskara e seus três
discriminantes, sistema e seus três casos, formatação pt-BR), demo e
gráfico determinísticos, o servidor (health/demo/POST/página/404/400) e
a CLI no arquivo de exemplo.

## Privacidade

Nada sai desta máquina: o servidor escuta só em `127.0.0.1`, não há CDN,
fonte externa, analytics nem chamada de rede.

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
