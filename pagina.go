package main

// Página web: sépia/preto de arquivo, linha do tempo de histórias.
const paginaHTML = `<!doctype html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 295 · Memória Coletiva</title>
<style>
:root{--bg:#120d08;--card:rgba(232,200,138,.07);--linha:rgba(232,200,138,.28);--txt:#faf0dd;--mut:#c8ab7e;--sepia:#a9742f;--claro:#e8c88a}
*{box-sizing:border-box}body{margin:0;background:radial-gradient(900px 520px at 90% -10%,rgba(169,116,47,.4),transparent),var(--bg);color:var(--txt);font-family:Georgia,serif;padding:30px}
header{display:flex;justify-content:space-between;flex-wrap:wrap;gap:14px;align-items:center}
h1{font-size:36px;margin:0;font-weight:600}h1 span{background:linear-gradient(90deg,var(--sepia),var(--claro));-webkit-background-clip:text;background-clip:text;color:transparent}
.pilulas b{border:1px solid var(--linha);border-radius:999px;padding:7px 15px;font-size:13px;color:var(--mut);font-family:system-ui}.pilulas b.on{background:linear-gradient(90deg,var(--sepia),var(--claro));color:#1d1206;border:0}
.grade{display:grid;grid-template-columns:repeat(auto-fit,minmax(230px,1fr));gap:16px;margin:24px 0}
.cartao{background:var(--card);border:1px solid var(--linha);border-radius:20px;padding:20px;backdrop-filter:blur(8px)}
.numero{font-size:52px;font-weight:700;color:var(--claro);line-height:1}
.rotulo{color:var(--mut);font-size:12px;text-transform:uppercase;letter-spacing:.1em;font-family:system-ui}
.linha{position:relative;margin:10px 0 0 14px;padding-left:34px;border-left:2px dashed var(--linha)}
.ficha{position:relative;background:var(--card);border:1px solid var(--linha);border-radius:16px;padding:14px 18px;margin:14px 0}
.ficha::before{content:"";position:absolute;left:-43px;top:20px;width:14px;height:14px;border-radius:50%;background:var(--sepia);border:3px solid var(--claro)}
.ficha .ano{color:var(--claro);font-weight:700;font-size:20px}
.chip{display:inline-block;border:1px solid var(--linha);border-radius:999px;padding:2px 10px;margin:4px 4px 0 0;font-size:12px;font-family:system-ui;color:var(--mut)}
.chip.publico{color:#b7e4a8;border-color:rgba(150,220,140,.5)}
.chip.restrito{color:#f2c078;border-color:rgba(242,192,120,.5)}
.chip.sem{color:#ff9a8a;border-color:rgba(255,140,120,.6)}
li{margin:7px 0;line-height:1.45}footer{color:var(--mut);margin-top:26px;font-size:13px;font-family:system-ui}
</style></head><body>
<header><h1>ARA 295 · <span>Memória Coletiva</span></h1>
<nav class="pilulas"><b class="on">Linha do tempo</b><b>Consentimento</b><b>Temas</b></nav></header>
<p id="sub" style="color:var(--mut)"></p>
<section class="grade">
 <article class="cartao"><div class="rotulo">Histórias no acervo</div><div class="numero" id="total">–</div><p id="narradores"></p></article>
 <article class="cartao"><div class="rotulo">Publicáveis</div><div class="numero" id="publicaveis">–</div><p>com consentimento público registrado</p></article>
 <article class="cartao"><div class="rotulo">Completude</div><div class="numero" id="completude">–</div><p id="transcritas"></p></article>
 <article class="cartao"><div class="rotulo">Sem consentimento</div><div class="numero" id="sem">–</div><p>não publicar até registrar</p></article>
</section>
<h2>Linha do tempo das histórias</h2>
<section class="linha" id="linha"></section>
<section class="grade">
 <article class="cartao"><h2>Temas do acervo</h2><div id="temas"></div></article>
 <article class="cartao"><h2>Alertas de arquivo</h2><ul id="alertas"></ul></article>
</section>
<footer>Local e privado: roda só em 127.0.0.1:2950, sem rede externa. Consentimento manda: sem registro, não publica.</footer>
<script>
fetch('/api/demo').then(r=>r.json()).then(a=>{
 document.getElementById('sub').textContent=a.arquivo;
 document.getElementById('total').textContent=a.total;
 document.getElementById('narradores').textContent=a.narradores+' narradores · '+a.duracaoTotalMin+' min de áudio';
 document.getElementById('publicaveis').textContent=a.publicaveisPct+'%';
 document.getElementById('completude').textContent=a.completudePct+'%';
 document.getElementById('transcritas').textContent=a.transcritasPct+'% com transcrição';
 document.getElementById('sem').textContent=a.semConsentimento;
 const rotulo=c=>c==='publico'?'público':c==='restrito'?'restrito à comunidade':c==='arquivo'?'só arquivo':'SEM CONSENTIMENTO';
 const classe=c=>c==='publico'?'publico':c==='restrito'?'restrito':c===''?'sem':'';
 document.getElementById('linha').innerHTML=a.historias.map(h=>'<article class="ficha"><span class="ano">'+h.ano+'</span> · <b>'+h.titulo+'</b><br><span style="color:var(--mut)">'+h.narrador+'</span><br>'+h.temas.map(t=>'<span class="chip">'+t+'</span>').join('')+'<span class="chip '+classe(h.consentimento)+'">'+rotulo(h.consentimento)+'</span></article>').join('');
 document.getElementById('temas').innerHTML=a.temas.map(t=>'<span class="chip">'+t.tema+' · '+t.total+'</span>').join('');
 document.getElementById('alertas').innerHTML=(a.alertas.length?a.alertas:['Nenhum alerta de arquivo.']).map(x=>'<li>'+x+'</li>').join('');
});
</script></body></html>`
