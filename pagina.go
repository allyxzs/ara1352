package main

const pageHTML = `<!doctype html>
<html lang="en">
<head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1352 — Dance Archive</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,-apple-system,"Segoe UI",sans-serif;background:radial-gradient(900px 500px at 15% -10%,#a78bfa33,transparent),radial-gradient(800px 500px at 100% 110%,#f472b62e,transparent),#150a24;color:#f5f2ff;min-height:100vh}
.wrap{max-width:1180px;margin:0 auto;padding:22px 18px 44px}
.top{display:flex;flex-wrap:wrap;gap:12px;align-items:center;justify-content:space-between}
.pill{background:rgba(255,255,255,.08);border:1px solid rgba(255,255,255,.18);border-radius:999px;padding:10px 18px;font-weight:700;backdrop-filter:blur(10px)}
.langs{display:flex;gap:8px;flex-wrap:wrap}.langs button{border:1px solid rgba(255,255,255,.25);background:rgba(255,255,255,.07);color:#fff;border-radius:999px;padding:9px 16px;font-weight:800;cursor:pointer}
.langs button.on{background:#a78bfa;color:#14101c;border-color:transparent}
h1{font-size:clamp(30px,5vw,52px);margin:26px 0 6px;line-height:1.05}.sub{color:#cfc8e8;font-size:18px;max-width:760px}
.grid{display:grid;grid-template-columns:minmax(0,1.35fr) minmax(0,1fr);gap:18px;margin-top:24px}
@media(max-width:820px){.grid{grid-template-columns:minmax(0,1fr)}}
.card{background:rgba(255,255,255,.07);border:1px solid rgba(255,255,255,.16);border-radius:26px;padding:22px;backdrop-filter:blur(12px);box-shadow:0 18px 50px rgba(0,0,0,.35)}
.hero-num{font-size:clamp(52px,9vw,92px);font-weight:900;line-height:1;background:linear-gradient(90deg,#a78bfa,#f472b6);-webkit-background-clip:text;background-clip:text;color:transparent}
.label{text-transform:uppercase;letter-spacing:.14em;font-size:12px;color:#a78bfa;font-weight:800}
textarea{width:100%;min-height:190px;background:rgba(0,0,0,.35);color:#f5f2ff;border:1px solid rgba(255,255,255,.2);border-radius:16px;padding:14px;font-family:ui-monospace,monospace;font-size:13px}
.btn{background:linear-gradient(90deg,#a78bfa,#f472b6);color:#14101c;border:0;border-radius:999px;padding:13px 24px;font-weight:900;cursor:pointer;margin-top:14px}
.btn.ghost{background:rgba(255,255,255,.09);color:#fff;border:1px solid rgba(255,255,255,.25);margin-left:8px}
.metrics{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:12px;margin-top:16px}
.metric{background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.13);border-radius:20px;padding:16px}
.metric b{font-size:34px;display:block}.items{margin-top:16px;display:grid;gap:10px}
.item{display:flex;flex-wrap:wrap;gap:8px;justify-content:space-between;align-items:center;background:rgba(255,255,255,.055);border:1px solid rgba(255,255,255,.12);border-radius:16px;padding:13px 16px}
.item .v{font-weight:900;color:#a78bfa;font-size:20px}.item small{color:#cfc8e8;display:block}
.warn{margin-top:12px;color:#ffd166;font-weight:700}.foot{color:#a99fc4;margin-top:26px;font-size:14px}
.drawers{grid-template-columns:repeat(auto-fit,minmax(210px,1fr))}.drawers .item{flex-direction:column;align-items:flex-start;border-top:6px solid #a78bfa}
</style></head>
<body><div class="wrap">
<div class="top"><div class="pill">ARA 1352 — Dance Archive</div>
<div class="langs" role="group" aria-label="Language">
<button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></div></div>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>

<div class="grid">
<section class="card"><div class="label" data-i18n="heroLabel"></div>
<div class="hero-num" id="heroValue">—</div>
<div class="metrics" id="metrics"></div>
<div class="items drawers" id="items"></div>
<div class="warn" id="warnings"></div></section>
<section class="card"><div class="label" data-i18n="inputLabel"></div>
<textarea id="input" spellcheck="false">{
 "records": [
  {
   "id": "VHS-1987",
   "title": "Spring Recital 1987",
   "year": 1987,
   "format": "vhs",
   "sizeMb": 0,
   "checksum": false,
   "copies": 1
  },
  {
   "id": "DAT-1994",
   "title": "Studio rehearsal audio",
   "year": 1994,
   "format": "dat",
   "sizeMb": 0,
   "checksum": true,
   "copies": 1
  },
  {
   "id": "MP4-2021",
   "title": "River Ballet premiere",
   "year": 2021,
   "format": "mp4",
   "sizeMb": 1840,
   "checksum": true,
   "copies": 3
  },
  {
   "id": "MOV-2019",
   "title": "Backstage interviews",
   "year": 2019,
   "format": "mov",
   "sizeMb": 960,
   "checksum": false,
   "copies": 2
  },
  {
   "id": "FLV-2009",
   "title": "Web clip, street battle",
   "year": 2009,
   "format": "flv",
   "sizeMb": 84,
   "checksum": true,
   "copies": 1
  },
  {
   "id": "MP4-2023",
   "title": "Dawn Finale, full cast",
   "year": 2023,
   "format": "mp4",
   "sizeMb": 2210,
   "checksum": true,
   "copies": 2
  }
 ]
}</textarea>
<button class="btn" id="run" data-i18n="run"></button><button class="btn ghost" id="demoBtn" data-i18n="demoBtn"></button>
<p class="foot" data-i18n="hint"></p></section>
</div>
<p class="foot" data-i18n="footer"></p>
</div>
<script>
const I18N={"en": {"run": "Run analysis", "demoBtn": "Load demo", "inputLabel": "Your JSON input", "hint": "Everything runs locally on 127.0.0.1 — nothing leaves this machine.", "footer": "Local and private · standard library only · EN / PT / ES with saved preference.", "badJson": "Invalid JSON — check the input and try again.", "title": "Dance Archive", "subtitle": "Preserve dance records and their metadata: copies, checksums, obsolete formats and preservation risk per drawer.", "heroLabel": "Records in the archive", "m_recordCount": "Records", "m_meanRisk": "Mean risk", "m_atRisk": "At risk (≥60)", "m_completeness": "Metadata %", "w_single_copy": "Some records have a single copy — duplicate them.", "w_missing_checksum": "Some records lack a checksum — integrity is unverified.", "w_obsolete_format": "Obsolete formats present — plan migration."}, "pt": {"run": "Executar análise", "demoBtn": "Carregar demo", "inputLabel": "Seu JSON de entrada", "hint": "Tudo roda localmente em 127.0.0.1 — nada sai desta máquina.", "footer": "Local e privado · só biblioteca padrão · EN / PT / ES com preferência salva.", "badJson": "JSON inválido — confira a entrada e tente de novo.", "title": "Arquivo de Dança", "subtitle": "Preserve registros e metadados de dança: cópias, checksums, formatos obsoletos e risco de preservação por gaveta.", "heroLabel": "Registros no arquivo", "m_recordCount": "Registros", "m_meanRisk": "Risco médio", "m_atRisk": "Em risco (≥60)", "m_completeness": "Metadados %", "w_single_copy": "Alguns registros têm cópia única — duplique-os.", "w_missing_checksum": "Alguns registros não têm checksum — integridade não verificada.", "w_obsolete_format": "Há formatos obsoletos — planeje a migração."}, "es": {"run": "Ejecutar análisis", "demoBtn": "Cargar demo", "inputLabel": "Tu JSON de entrada", "hint": "Todo se ejecuta localmente en 127.0.0.1 — nada sale de esta máquina.", "footer": "Local y privado · solo biblioteca estándar · EN / PT / ES con preferencia guardada.", "badJson": "JSON inválido — revisa la entrada e inténtalo de nuevo.", "title": "Archivo de Danza", "subtitle": "Preserva registros y metadatos de danza: copias, checksums, formatos obsoletos y riesgo de preservación por cajón.", "heroLabel": "Registros en el archivo", "m_recordCount": "Registros", "m_meanRisk": "Riesgo medio", "m_atRisk": "En riesgo (≥60)", "m_completeness": "Metadatos %", "w_single_copy": "Algunos registros tienen una sola copia — duplícalos.", "w_missing_checksum": "Algunos registros no tienen checksum — integridad no verificada.", "w_obsolete_format": "Hay formatos obsoletos — planifica la migración."}};
const METRICS=["recordCount", "meanRisk", "atRisk", "completeness"];
let lang=localStorage.getItem("ara1352-lang") || "en";
if(!I18N[lang]) lang="en";
let last=null;
function t(){return I18N[lang];}
function fmt(v){return (typeof v==="number")? (Math.round(v*10)/10).toString() : v;}
function render(){
  document.documentElement.lang = lang==="pt" ? "pt-BR" : lang;
  document.querySelectorAll("[data-i18n]").forEach(function(el){el.textContent=t()[el.getAttribute("data-i18n")]||"";});
  document.querySelectorAll("[data-lang]").forEach(function(b){b.classList.toggle("on",b.getAttribute("data-lang")===lang);});
  if(!last) return;
  document.getElementById("heroValue").textContent=fmt(last.metrics[METRICS[0]]);
  document.getElementById("metrics").innerHTML=METRICS.map(function(k){
    return '<div class="metric"><span class="label">'+(t()["m_"+k]||k)+'</span><b>'+fmt(last.metrics[k])+'</b></div>';}).join("");
  document.getElementById("items").innerHTML=last.items.map(function(it){
    return '<div class="item"><div><strong>'+it.name+'</strong><small>'+it.detail+'</small></div><span class="v">'+fmt(it.value)+'</span></div>';}).join("");
  document.getElementById("warnings").textContent=last.warnings.map(function(c){return "⚠ "+(t()["w_"+c]||c);}).join("  ");
}
document.querySelectorAll("[data-lang]").forEach(function(b){b.addEventListener("click",function(){
  lang=b.getAttribute("data-lang"); localStorage.setItem("ara1352-lang",lang); render();});});
function loadDemo(){fetch("/api/demo").then(function(r){return r.json();}).then(function(d){last=d;render();});}
document.getElementById("demoBtn").addEventListener("click",loadDemo);
document.getElementById("run").addEventListener("click",function(){
  let payload; try{payload=JSON.parse(document.getElementById("input").value);}
  catch(e){document.getElementById("warnings").textContent="⚠ "+t().badJson;return;}
  fetch("/api/audit",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(payload)})
    .then(function(r){return r.json();}).then(function(d){
      if(d.error){document.getElementById("warnings").textContent="⚠ "+d.error;return;}
      last=d;render();});
});
render(); loadDemo();
</script></body></html>
`
