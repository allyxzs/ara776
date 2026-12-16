package main

// Página-objeto: acampamento ao entardecer — tendas coloridas no gramado,
// fogueira, varal de luzinhas, placa de madeira com a higiene do lugar.
// HTML/CSS/JS inline, sem CDN, 100% offline.

import "strings"

func pagina() string {
	return strings.Replace(paginaHTML, "__JSON_DEMO__", jsonDemo, 1)
}

const paginaHTML = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 776 · Ambientes Efêmeros — acampamento dos PRs</title>
<style>
  * { box-sizing: border-box; }
  body { margin:0; font-family:Georgia,'Times New Roman',serif; color:#2b2118; background:#f6ecd9; }
  .ceu { position:relative; height:470px; overflow:hidden;
         background:linear-gradient(#2b3a67 0%, #7a4a7e 42%, #e8845c 68%, #f7b267 78%, #3d5a34 78.2%, #2e4726 100%); }
  .lua { position:absolute; right:90px; top:44px; width:54px; height:54px; border-radius:50%;
         background:#ffe8a3; box-shadow:0 0 34px 8px rgba(255,232,163,.55); }
  .estrela { position:absolute; width:3px; height:3px; border-radius:50%; background:#fff3d6; }
  .varal { position:absolute; left:0; right:0; top:96px; height:60px;
           border-top:3px dashed rgba(43,33,24,.55); border-radius:50%; }
  .luzinha { position:absolute; width:11px; height:11px; border-radius:50%;
             box-shadow:0 0 12px 3px rgba(255,209,102,.8); }
  .placa { position:absolute; left:34px; top:34px; background:#8a5a33; color:#fdf3e0;
           border:4px solid #5f3c1f; border-radius:8px; padding:14px 22px 10px;
           box-shadow:0 8px 16px rgba(30,20,10,.4); transform:rotate(-1.5deg); max-width:520px; }
  .placa h1 { margin:0; font-size:29px; }
  .placa h1 small { display:block; font-size:13px; letter-spacing:.28em; color:#ffd9a0; }
  .placa p { margin:6px 0 2px; font-style:italic; }
  .higiene { position:absolute; right:36px; top:150px; background:#fdf3e0; border:3px solid #5f3c1f;
             border-radius:10px; padding:8px 18px; text-align:center; transform:rotate(2deg); }
  .higiene b { font-size:40px; display:block; line-height:1; color:#2e4726; }
  .higiene span { font-size:12px; letter-spacing:.16em; text-transform:uppercase; }
  .tenda { position:absolute; bottom:64px; width:0; height:0;
           border-left:74px solid transparent; border-right:74px solid transparent; }
  .tenda::after { content:""; position:absolute; left:-24px; top:44px;
           border-left:24px solid transparent; border-right:24px solid transparent;
           border-bottom:52px solid #2b2118; }
  .bandeirinha { position:absolute; bottom:196px; width:0; height:0;
           border-top:9px solid transparent; border-bottom:9px solid transparent; }
  .fogueira { position:absolute; left:47%; bottom:52px; width:74px; height:26px;
              background:radial-gradient(ellipse at 50% 100%, #ffd166 0 26%, #f4841c 48%, #c92a2a 72%, transparent 74%);
              border-radius:50% 50% 8px 8px; animation:treme 1.1s ease-in-out infinite alternate; }
  @keyframes treme { from { transform:scaleY(.92); } to { transform:scaleY(1.08); } }
  .troncos { position:absolute; left:calc(47% - 6px); bottom:40px; width:86px; height:12px;
             background:repeating-linear-gradient(90deg,#5f3c1f 0 20px,#4a2d15 20px 24px); border-radius:6px; }
  main { max-width:1060px; margin:0 auto; padding:30px 24px 54px; display:grid;
         grid-template-columns:1fr 1fr; gap:24px; }
  @media (max-width:900px){ main{grid-template-columns:1fr;} }
  section { background:#fffaf0; border:2px solid #d9c39a; border-radius:12px; padding:18px 20px;
            box-shadow:0 4px 10px rgba(95,60,31,.14); }
  h2 { margin:0 0 10px; font-size:18px; color:#5f3c1f; }
  textarea { width:100%; height:260px; font-family:"Courier New",monospace; font-size:13px;
             border:1px solid #b08968; border-radius:8px; padding:10px; background:#fffdf7; }
  button { margin-top:10px; background:#2e4726; color:#f6ecd9; border:none; padding:10px 22px;
           font-family:inherit; font-size:16px; border-radius:8px; cursor:pointer; }
  button:hover { background:#3d5a34; }
  ul { list-style:none; margin:0; padding:0; }
  li { padding:9px 12px; margin-bottom:9px; border-radius:8px; background:#f6ecd9;
       border-left:8px solid #2f9e44; font-size:15px; }
  li.orfao { border-color:#c92a2a; } li.expirado { border-color:#e8590c; }
  li.expirando { border-color:#f08c00; } li.ativo { border-color:#2f9e44; }
  .selo { font-weight:bold; text-transform:uppercase; font-size:12px; letter-spacing:.1em; }
  footer { text-align:center; padding:0 24px 34px; color:#7a5c3e; font-size:14px; }
</style>
</head>
<body>
<div class="ceu" id="ceu">
  <div class="lua"></div>
  <div class="varal" id="varal"></div>
  <div class="placa">
    <h1><small>ARA 776 · ENGENHARIA &amp; QUALIDADE</small>Ambientes Efêmeros</h1>
    <p>Cada PR levanta sua tenda — e desmonta no prazo, sem deixar órfã no gramado.</p>
  </div>
  <div class="higiene"><b id="score">–</b><span>higiene /100</span></div>
  <div class="tenda" style="left:6%;border-bottom:118px solid #e8590c"></div>
  <div class="tenda" style="left:24%;border-bottom:96px solid #1971c2;bottom:58px"></div>
  <div class="tenda" style="left:63%;border-bottom:108px solid #2f9e44"></div>
  <div class="tenda" style="left:81%;border-bottom:88px solid #f08c00;bottom:56px"></div>
  <div class="bandeirinha" style="left:calc(6% + 74px);border-left:30px solid #c92a2a"></div>
  <div class="bandeirinha" style="left:calc(63% + 74px);border-left:30px solid #ffd166"></div>
  <div class="fogueira"></div><div class="troncos"></div>
</div>
<main>
  <section>
    <h2>📋 Registro do acampamento (JSON)</h2>
    <textarea id="entrada">__JSON_DEMO__</textarea>
    <button id="ronda">Fazer a ronda</button>
    <p id="erro" style="color:#c92a2a"></p>
    <p id="resumo"></p>
  </section>
  <section>
    <h2>⛺ Tendas na ronda (órfãs primeiro)</h2>
    <ul id="lista"></ul>
  </section>
</main>
<footer>Análise local e fictícia: nenhum ambiente real é criado ou destruído.
Servidor só em 127.0.0.1:7760, sem rede, sem telemetria.</footer>
<script>
const ceu = document.getElementById('ceu');
for (let i = 0; i < 40; i++) {
  const e = document.createElement('span');
  e.className = 'estrela';
  e.style.left = ((i * 173) % 100) + '%';
  e.style.top = (12 + (i * 37) % 150) + 'px';
  ceu.appendChild(e);
}
const varal = document.getElementById('varal');
const cores = ['#ffd166','#ff8fa3','#8ce99a','#74c0fc'];
for (let i = 0; i < 16; i++) {
  const l = document.createElement('span');
  l.className = 'luzinha';
  l.style.left = (4 + i * 6) + '%';
  l.style.top = (6 + Math.sin(i / 15 * Math.PI) * 34) + 'px';
  l.style.background = cores[i % 4];
  varal.appendChild(l);
}
function mostrar(r) {
  document.getElementById('score').textContent = r.score;
  document.getElementById('resumo').textContent =
    r.total + ' tendas · custo acumulado R$ ' + r.custo_acumulado.toFixed(2).replace('.', ',') +
    ' · desmontar expiradas+órfãs economiza R$ ' + r.economia_dia.toFixed(2).replace('.', ',') +
    '/dia. ' + r.veredito;
  const ul = document.getElementById('lista');
  ul.innerHTML = '';
  for (const av of r.avaliacoes) {
    const li = document.createElement('li');
    li.className = av.estado;
    li.innerHTML = '<span class="selo">' + av.estado + '</span> <b>PR #' + av.pr + '</b> ' +
      av.branch + ' (' + av.autor + ')<br>restante ' + av.restante_horas.toFixed(1) +
      'h · acumulado R$ ' + av.custo_acumulado.toFixed(2).replace('.', ',') + '<br>→ ' + av.acao;
    ul.appendChild(li);
  }
}
fetch('/api/demo').then(r => r.json()).then(mostrar);
document.getElementById('ronda').addEventListener('click', async () => {
  const erro = document.getElementById('erro');
  erro.textContent = '';
  const resp = await fetch('/api/analisar', { method: 'POST', body: document.getElementById('entrada').value });
  const dados = await resp.json();
  if (!resp.ok) { erro.textContent = dados.erro || 'JSON inválido'; return; }
  mostrar(dados);
});
</script>
</body>
</html>
`
