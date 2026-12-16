// pagina.go — UI do ARA 124: escuro índigo, vidro, neon azul, o
// gráfico da função como herói (plano cartesiano com grade, reta,
// raiz e intercepto marcados). Interação: sliders a/b redesenham a
// reta ao vivo e a equação se resolve passo a passo.
package main

import "fmt"

func paginaHTML() string {
	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 124 · Álgebra Amigável</title>
<style>
  :root{--fundo:#07081f;--vidro:rgba(129,140,248,.09);--borda:rgba(129,140,248,.3);
    --texto:#eef2ff;--suave:#a5b4fc;--azul:#38bdf8;--indigo:#818cf8;--rosa:#f472b6;--lima:#a3e635}
  *{box-sizing:border-box} body{margin:0;font-family:"Segoe UI",system-ui,sans-serif;color:var(--texto);
    background:radial-gradient(900px 520px at 82%% -10%%,#312e81 0,transparent 60%%),
               radial-gradient(700px 460px at -10%% 110%%,#1e1b4b 0,transparent 55%%),var(--fundo);min-height:100vh}
  .wrap{max-width:1180px;margin:0 auto;padding:28px 22px 48px}
  header{display:flex;flex-wrap:wrap;gap:16px;align-items:center;justify-content:space-between}
  .marca{display:flex;gap:14px;align-items:center}
  .logo{width:54px;height:54px;border-radius:16px;display:grid;place-items:center;font-weight:800;font-size:20px;
    background:linear-gradient(135deg,#4f46e5,#38bdf8);color:#fff;box-shadow:0 0 30px rgba(56,189,248,.45)}
  h1{margin:0;font-size:30px} h1 span{color:var(--azul)}
  .sub{color:var(--suave);margin-top:3px}
  nav{display:flex;gap:8px} nav a{color:var(--suave);text-decoration:none;padding:8px 16px;border-radius:999px;
    border:1px solid var(--borda);background:var(--vidro);font-size:14px}
  nav a.ativo{color:#0d1030;background:linear-gradient(90deg,#818cf8,#38bdf8);font-weight:700;border-color:transparent}
  .grade{display:grid;grid-template-columns:1.25fr 1fr;gap:18px;margin-top:22px}
  @media(max-width:900px){.grade{grid-template-columns:1fr}}
  .cartao{background:var(--vidro);border:1px solid var(--borda);border-radius:24px;padding:24px;
    backdrop-filter:blur(14px);box-shadow:0 18px 44px rgba(0,0,0,.45)}
  .expressao{font-size:52px;font-weight:800;line-height:1.1;
    background:linear-gradient(90deg,#818cf8,#38bdf8);-webkit-background-clip:text;background-clip:text;color:transparent}
  .palco{background:rgba(0,0,0,.32);border:1px solid var(--borda);border-radius:20px;margin-top:16px;padding:8px}
  #plano{width:100%%;display:block}
  .controle{margin:18px 0}
  .linha-slider{display:flex;justify-content:space-between;color:var(--suave);font-size:15px}
  .linha-slider b{color:var(--texto);font-size:22px}
  input[type=range]{width:100%%;accent-color:#38bdf8;height:30px}
  .metricas{display:grid;grid-template-columns:repeat(3,1fr);gap:14px;margin-top:18px}
  .metrica{background:rgba(0,0,0,.28);border:1px solid var(--borda);border-radius:18px;padding:16px}
  .metrica small{color:var(--suave);text-transform:uppercase;letter-spacing:1px;font-size:11px}
  .metrica b{display:block;font-size:30px;margin-top:2px}
  .tabela{display:flex;gap:8px;flex-wrap:wrap;margin-top:16px}
  .celula{background:rgba(56,189,248,.12);border:1px solid var(--borda);border-radius:12px;
    padding:8px 12px;font-size:14px;text-align:center}
  .celula b{display:block;font-size:17px;color:var(--azul)}
  .leitura{border-left:4px solid var(--azul);background:rgba(56,189,248,.08);
    padding:14px 18px;border-radius:0 16px 16px 0;margin-top:18px;line-height:1.55}
  .equacao-inputs{display:grid;grid-template-columns:repeat(4,1fr);gap:10px;margin:14px 0}
  .equacao-inputs label{color:var(--suave);font-size:13px;display:grid;gap:6px}
  .equacao-inputs input{background:rgba(0,0,0,.4);border:1px solid var(--borda);color:var(--texto);
    border-radius:12px;padding:10px;font-size:17px;text-align:center;width:100%%}
  button.acao{border:none;cursor:pointer;border-radius:999px;padding:13px 26px;font-weight:800;font-size:16px;
    background:linear-gradient(90deg,#818cf8,#38bdf8);color:#0d1030}
  .passo{font-family:ui-monospace,Consolas,monospace;font-size:16px;padding:10px 14px;margin-top:8px;
    background:rgba(0,0,0,.3);border:1px solid rgba(129,140,248,.2);border-radius:12px}
  .passo small{color:var(--suave);font-family:"Segoe UI",system-ui,sans-serif}
  .passo.final{border-color:var(--lima);color:var(--lima);font-weight:700;font-size:20px}
  footer{color:var(--suave);margin-top:26px;font-size:13px;text-align:center}
</style>
</head>
<body>
<div class="wrap">
  <header>
    <div class="marca"><div class="logo">124</div>
      <div><h1>Álgebra <span>Amigável</span></h1>
      <div class="sub">Equações e funções sem trauma — a balança, não a decoreba</div></div>
    </div>
    <nav><a class="ativo" href="#">Laboratório</a><a href="/api/demo">API demo</a><a href="/api/health">Saúde</a></nav>
  </header>

  <div class="grade">
    <section class="cartao">
      <div class="expressao" id="expressao">f(x) = 2,5x + 6</div>
      <div style="color:var(--suave)" id="contexto">o táxi: R$ 6 de bandeirada + R$ 2,50 por km</div>
      <div class="palco"><svg id="plano" viewBox="0 0 640 440" role="img"
        aria-label="Gráfico da função"></svg></div>
      <div class="tabela" id="tabela"></div>
    </section>

    <section class="cartao">
      <div class="controle">
        <div class="linha-slider"><span>a · inclinação (preço do km)</span><b id="a-rotulo">2,5</b></div>
        <input type="range" id="a" min="-5" max="5" step="0.5" value="2.5">
      </div>
      <div class="controle">
        <div class="linha-slider"><span>b · ponto de partida (bandeirada)</span><b id="b-rotulo">6</b></div>
        <input type="range" id="b" min="-10" max="10" step="1" value="6">
      </div>
      <div class="metricas">
        <div class="metrica"><small>Raiz (f(x)=0)</small><b id="raiz">–</b></div>
        <div class="metrica"><small>Cruza o eixo y</small><b id="intercepto">–</b></div>
        <div class="metrica"><small>Comportamento</small><b id="inclinacao" style="font-size:20px;padding-top:8px">–</b></div>
      </div>
      <div class="leitura" id="leitura"></div>

      <h2 style="margin:26px 0 0">Resolver a equação, passo a passo</h2>
      <p style="color:var(--suave);margin:6px 0 0">a·x + b = c·x + d — mude os números e desmonte a balança:</p>
      <div class="equacao-inputs">
        <label>a<input type="number" id="ea" value="3" step="any"></label>
        <label>b<input type="number" id="eb" value="5" step="any"></label>
        <label>c<input type="number" id="ec" value="1" step="any"></label>
        <label>d<input type="number" id="ed" value="17" step="any"></label>
      </div>
      <button class="acao" id="resolver">Resolver</button>
      <div id="passos"></div>
    </section>
  </div>

  <footer>ARA 124 · roda só em 127.0.0.1:%d · nenhum dado sai desta máquina</footer>
</div>
<script>
const fmt = n => {
  const r = Math.round(n * 10000) / 10000;
  return r.toLocaleString("pt-BR", {maximumFractionDigits: 4});
};
const termo = (coef, v) => coef === 1 ? v : coef === -1 ? "-" + v : fmt(coef) + v;
function expressaoLinear(a, b) {
  if (a === 0) return fmt(b);
  let t = termo(a, "x");
  if (b > 0) t += " + " + fmt(b);
  else if (b < 0) t += " - " + fmt(-b);
  return t;
}
const $ = id => document.getElementById(id);

function desenhar() {
  const a = Number($("a").value), b = Number($("b").value);
  $("a-rotulo").textContent = fmt(a);
  $("b-rotulo").textContent = fmt(b);
  $("expressao").textContent = "f(x) = " + expressaoLinear(a, b);
  $("intercepto").textContent = fmt(b);
  $("raiz").textContent = a !== 0 ? fmt(-b / a) : "—";
  $("inclinacao").textContent = a > 0 ? "crescente ↗" : a < 0 ? "decrescente ↘" : "constante →";
  $("leitura").textContent = a === 0
    ? "Sem x na conta, f(x) vale sempre " + fmt(b) + ": reta horizontal. O b é onde ela cruza o eixo y."
    : "O a (" + fmt(a) + ") é a inclinação: a cada passo de 1 em x, f(x) muda " + fmt(a) +
      ". O b (" + fmt(b) + ") é o ponto de partida. A raiz " + fmt(-b / a) +
      " é onde a reta cruza o eixo x.";
  // plano cartesiano
  const L = 640, A = 440, xMin = -8, xMax = 8, yMin = -12, yMax = 16;
  const xDe = x => (x - xMin) / (xMax - xMin) * L;
  const yDe = y => (yMax - y) / (yMax - yMin) * A;
  let svg = "";
  for (let gx = xMin; gx <= xMax; gx++) {
    svg += '<line x1="' + xDe(gx) + '" y1="0" x2="' + xDe(gx) + '" y2="' + A +
      '" stroke="' + (gx === 0 ? "#6366f1" : "#23265a") + '" stroke-width="' + (gx === 0 ? 2 : 1) + '"/>';
    if (gx !== 0) svg += '<text x="' + xDe(gx) + '" y="' + (yDe(0) + 18) +
      '" text-anchor="middle" fill="#a5b4fc" font-size="12">' + gx + '</text>';
  }
  for (let gy = yMin; gy <= yMax; gy += 2) {
    svg += '<line x1="0" y1="' + yDe(gy) + '" x2="' + L + '" y2="' + yDe(gy) +
      '" stroke="' + (gy === 0 ? "#6366f1" : "#23265a") + '" stroke-width="' + (gy === 0 ? 2 : 1) + '"/>';
    if (gy !== 0) svg += '<text x="' + (xDe(0) - 8) + '" y="' + (yDe(gy) + 4) +
      '" text-anchor="end" fill="#a5b4fc" font-size="12">' + gy + '</text>';
  }
  // reta recortada na janela
  const pontos = [];
  for (let x = xMin; x <= xMax; x += 0.25) {
    const y = a * x + b;
    if (y >= yMin - 1 && y <= yMax + 1) pontos.push([x, Math.max(yMin, Math.min(yMax, y))]);
  }
  if (pontos.length > 1) {
    svg += '<path d="' + pontos.map((p, i) => (i ? "L" : "M") + xDe(p[0]).toFixed(1) + "," + yDe(p[1]).toFixed(1)).join(" ") +
      '" fill="none" stroke="#38bdf8" stroke-width="4.5" stroke-linecap="round"/>';
  }
  if (b >= yMin && b <= yMax) {
    svg += '<circle cx="' + xDe(0) + '" cy="' + yDe(b) + '" r="7" fill="#a3e635" stroke="#0d1030" stroke-width="2"/>' +
      '<text x="' + (xDe(0) + 12) + '" y="' + (yDe(b) - 8) + '" fill="#a3e635" font-size="14" font-weight="bold">b = ' + fmt(b) + '</text>';
  }
  if (a !== 0) {
    const raiz = -b / a;
    if (raiz >= xMin && raiz <= xMax) {
      svg += '<circle cx="' + xDe(raiz) + '" cy="' + yDe(0) + '" r="7" fill="#f472b6" stroke="#0d1030" stroke-width="2"/>' +
        '<text x="' + (xDe(raiz) + 12) + '" y="' + (yDe(0) - 10) + '" fill="#f472b6" font-size="14" font-weight="bold">raiz ' + fmt(raiz) + '</text>';
    }
  }
  $("plano").innerHTML = svg;
  // tabela de valores
  let celulas = "";
  for (let x = -3; x <= 3; x++) {
    celulas += '<div class="celula">x = ' + x + '<b>' + fmt(a * x + b) + '</b></div>';
  }
  $("tabela").innerHTML = celulas;
}

function resolver() {
  const a = Number($("ea").value), b = Number($("eb").value);
  const c = Number($("ec").value), d = Number($("ed").value);
  const passos = [];
  passos.push([expressaoLinear(a, b) + " = " + expressaoLinear(c, d),
    "a equação é uma balança: o que faz de um lado, faz do outro"]);
  const coefX = a - c, constante = d - b;
  if (c !== 0) passos.push([expressaoLinear(coefX, b) + " = " + fmt(d),
    "juntei os termos com x de um lado só"]);
  if (b !== 0) passos.push([termo(coefX, "x") + " = " + fmt(constante),
    "isolei o termo com x"]);
  if (coefX !== 0) {
    if (coefX !== 1) passos.push(["x = " + fmt(constante) + " ÷ " + fmt(coefX),
      "desfiz a multiplicação dividindo os dois lados"]);
    passos.push(["x = " + fmt(constante / coefX), "conferindo: " +
      fmt(a * (constante / coefX) + b) + " = " + fmt(c * (constante / coefX) + d) + " ✓"]);
  } else if (constante === 0) {
    passos.push(["0 = 0", "os dois lados são a mesma reta: infinitas soluções"]);
  } else {
    passos.push(["0 = " + fmt(constante), "contradição: retas paralelas, nenhuma solução"]);
  }
  $("passos").innerHTML = passos.map((p, i) =>
    '<div class="passo' + (i === passos.length - 1 ? " final" : "") + '">' + p[0] +
    ' <small>← ' + p[1] + '</small></div>').join("");
}

$("a").addEventListener("input", desenhar);
$("b").addEventListener("input", desenhar);
$("resolver").onclick = resolver;
desenhar();
resolver();
</script>
</body>
</html>
`, portaPadrao)
}
