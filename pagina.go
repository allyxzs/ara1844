package main

const pageHTML = `<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1844 — Night Train Planner</title><style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,-apple-system,'Segoe UI',sans-serif;background:radial-gradient(900px 500px at 85% -10%,#a78bfa33,transparent),#070b14;color:#e8eef8;padding:22px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between;max-width:1220px;margin:0 auto 18px}
h1{font-size:clamp(26px,4vw,42px);margin:0}.slogan{color:#aebdd2;margin:6px 0 0;max-width:720px}
.langs{display:flex;gap:6px;flex-wrap:wrap}.langs button,.pill{background:#ffffff14;border:1px solid #ffffff2b;color:#e8eef8;border-radius:999px;padding:8px 16px;cursor:pointer;font-weight:700}
.langs button.on{background:#a78bfa;color:#10131c;border-color:#a78bfa}
main{max-width:1220px;margin:auto}.wrap{display:grid;grid-template-columns:380px 1fr;gap:18px}.hero{position:sticky;top:18px}
.glass{background:linear-gradient(160deg,#ffffff14,#ffffff08);border:1px solid #ffffff22;border-radius:24px;padding:20px;backdrop-filter:blur(10px);box-shadow:0 18px 50px #0008}
.hero svg{width:100%;height:auto;display:block}
.stats{display:flex;flex-wrap:wrap;gap:12px;margin:16px 0}.stat{flex:1 1 150px}.stat b{font-size:34px;color:#a78bfa;display:block}.stat span{color:#aebdd2;font-size:13px;text-transform:uppercase;letter-spacing:.08em}
.controls{display:flex;flex-wrap:wrap;gap:14px;align-items:center;margin:16px 0}.controls label{color:#c7d3e6;font-weight:600}
input[type=range]{accent-color:#a78bfa;width:min(280px,70vw)}
.cards{display:grid;gap:14px;grid-template-columns:repeat(auto-fit,minmax(270px,1fr))}
.card h3{margin:0 0 4px;font-size:19px}.tag{color:#a78bfa;font-weight:700;font-size:13px;text-transform:uppercase;letter-spacing:.06em}
.big{font-size:26px;font-weight:800;margin:10px 0 2px}.detail{color:#aebdd2}.bar{height:10px;background:#ffffff1c;border-radius:99px;overflow:hidden;margin:12px 0 6px}.bar i{display:block;height:100%;background:linear-gradient(90deg,#a78bfa,#ffffff);border-radius:99px}
.notes{color:#fcd9a8;font-size:14px;margin:8px 0 0;padding-left:18px}
textarea{width:100%;min-height:110px;background:#0b1220;color:#e8eef8;border:1px solid #ffffff2b;border-radius:16px;padding:12px;font-family:ui-monospace,monospace}
footer{max-width:1220px;margin:22px auto 0;color:#8fa1ba;font-size:14px}
@media(max-width:820px){.wrap{display:block!important}.hero{position:static!important;margin-bottom:16px}}
</style></head><body>
<header><div><h1 data-i="title"></h1><p class="slogan" data-i="slogan"></p></div>
<div class="langs" role="group" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></div></header>
<main><div class="wrap">
<section class="glass hero"><svg viewBox="0 0 640 300" role="img" aria-label="sleeper cabin bunks"><rect x="70" y="40" width="500" height="220" rx="26" fill="#17122b" stroke="#a78bfa" stroke-width="3"/><rect x="400" y="65" width="140" height="105" rx="14" fill="#0b1026" stroke="#475569"/><circle cx="505" cy="92" r="16" fill="#fde68a"/><circle cx="435" cy="90" r="3" fill="#e2e8f0"/><circle cx="462" cy="120" r="3" fill="#e2e8f0"/><circle cx="520" cy="140" r="3" fill="#e2e8f0"/><rect x="105" y="105" width="250" height="26" rx="10" fill="#a78bfa" opacity=".85"/><rect x="105" y="85" width="62" height="22" rx="9" fill="#e2e8f0"/><rect x="105" y="195" width="250" height="26" rx="10" fill="#a78bfa" opacity=".55"/><rect x="105" y="175" width="62" height="22" rx="9" fill="#cbd5e1"/><path d="M375 105v116M360 130h30M360 160h30M360 190h30" stroke="#94a3b8" stroke-width="5" stroke-linecap="round"/><path d="M70 272h500" stroke="#334155" stroke-width="6" stroke-linecap="round"/></svg>
<div class="stats"><div class="stat"><b id="best">–</b><span data-i="best"></span></div>
<div class="stat"><b id="count">–</b><span data-i="items"></span></div>
<div class="stat"><b id="avg">–</b><span data-i="avg"></span></div></div>
<p class="detail"><span data-i="demo"></span> · <span data-i="chartTitle"></span></p></section>
<section><div class="controls glass"><label><span data-i="filter"></span> <b id="fval">0</b><br>
<input id="filter" type="range" min="0" max="100" value="0"></label>
<button class="pill" id="sort" data-i="sort"></button><button class="pill" id="run" data-i="run"></button></div>
<div class="cards" id="cards"></div>
<div class="glass" style="margin-top:16px"><label data-i="paste"></label>
<textarea id="input" spellcheck="false" placeholder='{"routes":[{"name","from","to","depart":"21:40","arrive":"07:15","berth":"seat|couchette|sleeper|private","price","borderStops","wakeUps"}]}'></textarea>
<p><button class="pill" id="analyse" data-i="analyse"></button> <span id="err" class="detail"></span></p></div>
</section></div></main>
<footer data-i="footer"></footer>
<script>
const I18N={"en": {"title": "ARA 1844 — Night Train Planner", "slogan": "Berths, borders and morning arrivals — sleep your way across the map.", "filter": "Dim the cabin lights (minimum score)", "chartTitle": "Night-train comfort score", "best": "Best pick", "items": "Options", "avg": "Average score", "score": "score", "sort": "Sort: best first", "sortAsc": "Sort: worst first", "run": "Reload demo", "paste": "Paste your JSON and analyse it locally", "analyse": "Analyse", "error": "Could not analyse that JSON.", "footer": "Local only · 127.0.0.1 · no network, no telemetry · fictional demo data", "chart": "Score chart", "notes": "Notes", "lang": "Language", "demo": "Deterministic demo"}, "pt": {"title": "ARA 1844 — Planejador de Trem Noturno", "slogan": "Beliches, fronteiras e chegadas pela manhã — durma atravessando o mapa.", "filter": "Apagar as luzes da cabine (nota mínima)", "chartTitle": "Nota de conforto do trem noturno", "best": "Melhor escolha", "items": "Opções", "avg": "Nota média", "score": "nota", "sort": "Ordenar: melhores primeiro", "sortAsc": "Ordenar: piores primeiro", "run": "Recarregar demo", "paste": "Cole seu JSON e analise localmente", "analyse": "Analisar", "error": "Não foi possível analisar esse JSON.", "footer": "Só local · 127.0.0.1 · sem rede, sem telemetria · dados fictícios da demo", "chart": "Gráfico de notas", "notes": "Observações", "lang": "Idioma", "demo": "Demo determinística"}, "es": {"title": "ARA 1844 — Planificador de Tren Nocturno", "slogan": "Literas, fronteras y llegadas por la mañana — duerme cruzando el mapa.", "filter": "Apagar las luces de la cabina (nota mínima)", "chartTitle": "Nota de confort del tren nocturno", "best": "Mejor opción", "items": "Opciones", "avg": "Nota media", "score": "nota", "sort": "Ordenar: mejores primero", "sortAsc": "Ordenar: peores primero", "run": "Recargar demo", "paste": "Pega tu JSON y analízalo localmente", "analyse": "Analizar", "error": "No se pudo analizar ese JSON.", "footer": "Solo local · 127.0.0.1 · sin red, sin telemetría · datos ficticios de la demo", "chart": "Gráfico de notas", "notes": "Notas", "lang": "Idioma", "demo": "Demo determinista"}};
let lang=localStorage.getItem('ara1844-lang')||'en'; if(!I18N[lang])lang='en';
let data=null,asc=false;
function t(k){return I18N[lang][k]||k}
function applyLang(){document.documentElement.lang=lang==='pt'?'pt-BR':lang;document.title=t('title');
 document.querySelectorAll('[data-i]').forEach(e=>{e.textContent=t(e.dataset.i)});
 document.querySelectorAll('[data-lang]').forEach(b=>b.classList.toggle('on',b.dataset.lang===lang));
 document.getElementById('sort').textContent=t(asc?'sortAsc':'sort');render()}
function esc(s){return String(s).replace(/[&<>"]/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;'}[c]))}
function render(){if(!data)return;const min=+document.getElementById('filter').value;
 document.getElementById('fval').textContent=min;
 const items=data.items.filter(i=>i.score>=min).slice().sort((x,y)=>asc?x.score-y.score:y.score-x.score);
 document.getElementById('best').textContent=data.best;document.getElementById('count').textContent=data.items.length;
 document.getElementById('avg').textContent=(data.items.reduce((s,i)=>s+i.score,0)/data.items.length).toFixed(1);
 document.getElementById('cards').innerHTML=items.map(i=>'<article class="glass card"><div><div class="tag">'+esc(i.tag)+'</div><h3>'+esc(i.name)+'</h3><div class="big">'+esc(i.main)+'</div><div class="detail">'+esc(i.detail)+'</div>'+
 (i.notes&&i.notes.length?'<ul class="notes">'+i.notes.map(n=>'<li>'+esc(n)+'</li>').join('')+'</ul>':'')+
 '</div><div><div class="bar"><i style="width:'+Math.max(0,Math.min(100,i.score))+'%"></i></div><div class="detail">'+i.score.toFixed(1)+' / 100 '+esc(t('score'))+'</div></div></article>').join('')}
function load(){fetch('/api/demo').then(r=>r.json()).then(d=>{data=d;render()})}
document.querySelectorAll('[data-lang]').forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem('ara1844-lang',lang);applyLang()});
document.getElementById('filter').oninput=render;
document.getElementById('sort').onclick=()=>{asc=!asc;applyLang()};
document.getElementById('run').onclick=load;
document.getElementById('analyse').onclick=()=>{let body;try{body=JSON.parse(document.getElementById('input').value)}catch(e){document.getElementById('err').textContent=t('error');return}
 fetch('/api/plan',{method:'POST',headers:{'content-type':'application/json'},body:JSON.stringify(body)})
 .then(r=>r.json().then(d=>{if(!r.ok)throw new Error(d.error||'');data=d;document.getElementById('err').textContent='';render()}))
 .catch(()=>{document.getElementById('err').textContent=t('error')})};
applyLang();load();
</script></body></html>
`
