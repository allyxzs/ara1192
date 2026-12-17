package main

const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1192 — Healthy Relationships Journal</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 520px at 8% -12%,#155e75,transparent),radial-gradient(760px 520px at 112% 112%,#0e7490,transparent),#04141d;color:#ecfeff}
.wrap{max-width:1180px;margin:auto;padding:22px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(207,250,254,.08);border:1px solid rgba(165,243,252,.28);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#cffafe;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#a5f3fc,#67e8f9);color:#083344}
h1{font-size:clamp(30px,5vw,52px);margin:18px 0 4px}.sub{color:#a5d8e8;max-width:760px;line-height:1.55}
.warn{margin-top:16px;padding:15px 18px;border-radius:18px;background:rgba(240,171,252,.10);border:1px solid rgba(240,171,252,.45);color:#fae8ff;line-height:1.55}
.grid{display:grid;grid-template-columns:minmax(290px,400px) 1fr;gap:18px;margin-top:20px;align-items:start}
@media(max-width:860px){.grid{grid-template-columns:1fr}}
.card{background:rgba(207,250,254,.07);border:1px solid rgba(165,243,252,.22);border-radius:26px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.35)}
label{display:block;margin:14px 0 6px;color:#cffafe;font-weight:700}
input[type=date],input[type=text]{width:100%;padding:12px;border-radius:14px;border:1px solid rgba(165,243,252,.35);background:#03202e;color:#ecfeff;font-size:16px}
.slider{display:flex;align-items:center;gap:12px}.slider input{flex:1;accent-color:#67e8f9;min-width:0}
.val{flex:none;width:38px;height:38px;border-radius:12px;display:grid;place-items:center;background:linear-gradient(135deg,#a5f3fc,#22d3ee);color:#083344;font-weight:900;font-size:18px}
.btn{border:0;border-radius:999px;padding:12px 22px;font-weight:800;background:linear-gradient(90deg,#a5f3fc,#67e8f9);color:#083344;cursor:pointer;margin-top:16px}
.btn.ghost{background:transparent;color:#a5f3fc;border:1px solid rgba(165,243,252,.5);margin-left:8px}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(140px,1fr));gap:14px}
.kpi{background:rgba(207,250,254,.06);border:1px solid rgba(165,243,252,.18);border-radius:20px;padding:16px;min-width:0}
.kpi b{font-size:32px;display:block;overflow-wrap:anywhere}.kpi span{color:#a5d8e8;font-size:12px;text-transform:uppercase;letter-spacing:.07em}
.timeline{position:relative;margin-top:8px;padding-left:34px}
.timeline:before{content:"";position:absolute;left:13px;top:8px;bottom:8px;width:4px;border-radius:4px;background:linear-gradient(#a5f3fc,#0e7490)}
.day{position:relative;padding:13px 16px;border-radius:18px;background:rgba(207,250,254,.06);margin-top:12px;border:1px solid rgba(165,243,252,.16)}
.day:before{content:"";position:absolute;left:-30px;top:20px;width:16px;height:16px;transform:rotate(45deg);background:#a5f3fc;border:2px solid #ecfeff;box-shadow:0 0 14px #67e8f9}
.day.att{border-color:rgba(240,171,252,.55)}.day.att:before{background:#f0abfc;box-shadow:0 0 14px #f0abfc}
.day .row{display:flex;flex-wrap:wrap;gap:8px 14px;justify-content:space-between;align-items:baseline}
.score{font-size:26px;font-weight:900;color:#a5f3fc}
.meta{color:#a5d8e8;font-size:14px;line-height:1.5;overflow-wrap:anywhere}
.badge{display:inline-block;padding:3px 10px;border-radius:999px;background:rgba(240,171,252,.16);color:#f5d0fe;font-size:12px;font-weight:700;margin-top:6px}
.note{color:#8fc3d6;font-size:14px;line-height:1.55;margin-top:16px}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1192 ❄</strong></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<div class="warn" data-i18n="disclaimer"></div>
<div class="grid">
<section class="card"><h2 data-i18n="addTitle"></h2><p class="meta" data-i18n="scale"></p>
<label data-i18n="date"></label><input type="date" id="f-date" value="2026-12-18">
<label data-i18n="connection"></label><div class="slider"><input type="range" id="f-connection" min="1" max="5" step="1" value="4"><span class="val" id="v-connection">4</span></div>
<label data-i18n="calm"></label><div class="slider"><input type="range" id="f-calm" min="1" max="5" step="1" value="4"><span class="val" id="v-calm">4</span></div>
<label data-i18n="gratitude"></label><div class="slider"><input type="range" id="f-gratitude" min="1" max="5" step="1" value="4"><span class="val" id="v-gratitude">4</span></div>
<label data-i18n="conflict"></label><div class="slider"><input type="range" id="f-conflict" min="1" max="5" step="1" value="2"><span class="val" id="v-conflict">2</span></div>
<label data-i18n="note"></label><input type="text" id="f-note" maxlength="140">
<button class="btn" id="add" data-i18n="add"></button><button class="btn ghost" id="reset" data-i18n="reset"></button>
<p id="msg" class="note"></p><p class="note" data-i18n="privacy"></p></section>
<section class="card"><h2 data-i18n="indicators"></h2><div class="kpis">
<div class="kpi"><span data-i18n="wellbeing"></span><b id="k-well">–</b></div>
<div class="kpi"><span data-i18n="entries"></span><b id="k-count">–</b></div>
<div class="kpi"><span data-i18n="streak"></span><b id="k-streak">–</b></div>
<div class="kpi"><span data-i18n="trend"></span><b id="k-trend">–</b></div>
<div class="kpi"><span data-i18n="best"></span><b id="k-best">–</b></div>
<div class="kpi"><span data-i18n="worst"></span><b id="k-worst">–</b></div>
<div class="kpi"><span data-i18n="attention"></span><b id="k-att">–</b></div></div>
<h2 data-i18n="timeline"></h2><div class="timeline" id="timeline"></div></section>
</div></div>
<script>
const I18N={
en:{title:"Healthy Relationships Journal",subtitle:"A private ice-clear diary: rate connection, calm, gratitude and conflict each day (1–5) and watch averages, streaks, trend and attention days form a timeline.",disclaimer:"Honest note: this is a self-reflection journal, not therapy, and it does not replace a therapist or other professional. If there is violence, abuse or risk to anyone, seek professional help and local emergency services.",addTitle:"Add today's entry",scale:"Each score runs 1 (low) to 5 (high); for conflict, 5 means a lot of conflict.",date:"Date",connection:"Connection",calm:"Calm",gratitude:"Gratitude",conflict:"Conflict",note:"Note (optional)",notePh:"One line about today…",add:"Add entry",reset:"Reset to demo",timeline:"Ice timeline",indicators:"Indicators",entries:"Entries",wellbeing:"Avg wellbeing",streak:"Streak (days)",trend:"Trend",best:"Best day",worst:"Hardest day",attention:"Attention days",rising:"rising",stable:"stable",falling:"falling",high_conflict:"high conflict",low_calm:"low calm",low_connection:"low connection",low_wellbeing:"low wellbeing",ok:"Entry saved locally and timeline updated.",err:"Could not analyze: check the date and scores.",privacy:"Private by design: entries stay in this browser (localStorage) and on 127.0.0.1 only. Nothing leaves your machine."},
pt:{title:"Diário de Relações Saudáveis",subtitle:"Um diário privado e cristalino: avalie conexão, calma, gratidão e conflito a cada dia (1–5) e veja médias, sequência, tendência e dias de atenção formarem uma linha do tempo.",disclaimer:"Ressalva honesta: este é um diário de autorreflexão, não é terapia e não substitui terapeuta ou outro profissional. Em caso de violência, abuso ou risco para qualquer pessoa, procure ajuda profissional e os serviços locais de emergência.",addTitle:"Adicionar o registro de hoje",scale:"Cada nota vai de 1 (baixa) a 5 (alta); em conflito, 5 significa muito conflito.",date:"Data",connection:"Conexão",calm:"Calma",gratitude:"Gratidão",conflict:"Conflito",note:"Nota (opcional)",notePh:"Uma linha sobre hoje…",add:"Adicionar registro",reset:"Voltar à demo",timeline:"Linha do tempo de gelo",indicators:"Indicadores",entries:"Registros",wellbeing:"Bem-estar médio",streak:"Sequência (dias)",trend:"Tendência",best:"Melhor dia",worst:"Dia mais difícil",attention:"Dias de atenção",rising:"subindo",stable:"estável",falling:"caindo",high_conflict:"conflito alto",low_calm:"calma baixa",low_connection:"conexão baixa",low_wellbeing:"bem-estar baixo",ok:"Registro salvo localmente e linha do tempo atualizada.",err:"Não foi possível analisar: confira a data e as notas.",privacy:"Privado por desenho: os registros ficam neste navegador (localStorage) e só em 127.0.0.1. Nada sai da sua máquina."},
es:{title:"Diario de Relaciones Saludables",subtitle:"Un diario privado y cristalino: puntúa conexión, calma, gratitud y conflicto cada día (1–5) y mira cómo promedios, racha, tendencia y días de atención forman una línea de tiempo.",disclaimer:"Nota honesta: este es un diario de autorreflexión, no es terapia y no sustituye a un terapeuta u otro profesional. Si hay violencia, abuso o riesgo para cualquier persona, busca ayuda profesional y los servicios locales de emergencia.",addTitle:"Añadir el registro de hoy",scale:"Cada nota va de 1 (baja) a 5 (alta); en conflicto, 5 significa mucho conflicto.",date:"Fecha",connection:"Conexión",calm:"Calma",gratitude:"Gratitud",conflict:"Conflicto",note:"Nota (opcional)",notePh:"Una línea sobre hoy…",add:"Añadir registro",reset:"Volver a la demo",timeline:"Línea de tiempo de hielo",indicators:"Indicadores",entries:"Registros",wellbeing:"Bienestar medio",streak:"Racha (días)",trend:"Tendencia",best:"Mejor día",worst:"Día más difícil",attention:"Días de atención",rising:"subiendo",stable:"estable",falling:"bajando",high_conflict:"conflicto alto",low_calm:"calma baja",low_connection:"conexión baja",low_wellbeing:"bienestar bajo",ok:"Registro guardado localmente y línea de tiempo actualizada.",err:"No se pudo analizar: revisa la fecha y las notas.",privacy:"Privado por diseño: los registros quedan en este navegador (localStorage) y solo en 127.0.0.1. Nada sale de tu máquina."}};
let lang=localStorage.getItem("ara1192-lang")||"en"; if(!I18N[lang])lang="en";
let data=null, entries=null;
try{entries=JSON.parse(localStorage.getItem("ara1192-entries")||"null");}catch(e){entries=null;}
function esc(s){return String(s||"").replace(/[&<>"']/g,c=>({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;","'":"&#39;"}[c]));}
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 document.getElementById("f-note").placeholder=I18N[lang].notePh;
 if(data)render();}
function render(){const d=data,t=I18N[lang];
 document.getElementById("k-well").textContent=d.avg_wellbeing.toFixed(2);
 document.getElementById("k-count").textContent=d.count;
 document.getElementById("k-streak").textContent=d.current_streak_days+" / "+d.longest_streak_days;
 document.getElementById("k-trend").textContent=(d.trend>=0?"+":"")+d.trend.toFixed(2)+" "+t[d.trend_direction];
 document.getElementById("k-best").textContent=d.best_day.date.slice(5)+" · "+d.best_day.wellbeing.toFixed(2);
 document.getElementById("k-worst").textContent=d.worst_day.date.slice(5)+" · "+d.worst_day.wellbeing.toFixed(2);
 document.getElementById("k-att").textContent=d.attention_days.length;
 document.getElementById("timeline").innerHTML=d.entries.map(e=>'<div class="day'+(e.attention?" att":"")+'"><div class="row"><strong>'+e.date+'</strong><span class="score">'+e.wellbeing.toFixed(2)+'</span></div><div class="meta">'+t.connection+" "+e.connection+" · "+t.calm+" "+e.calm+" · "+t.gratitude+" "+e.gratitude+" · "+t.conflict+" "+e.conflict+(e.note?"<br>"+esc(e.note):"")+'</div>'+(e.attention?'<span class="badge">'+e.reasons.map(r=>t[r]).join(" · ")+"</span>":"")+"</div>").join("");}
async function analyze(){const r=await fetch("/api/analyze",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify({entries:entries})});
 if(!r.ok)throw 0; data=await r.json(); render();}
["connection","calm","gratitude","conflict"].forEach(k=>{const el=document.getElementById("f-"+k);
 el.oninput=()=>document.getElementById("v-"+k).textContent=el.value;});
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1192-lang",lang);apply();});
document.getElementById("add").onclick=async()=>{const e={date:document.getElementById("f-date").value,
 connection:+document.getElementById("f-connection").value,calm:+document.getElementById("f-calm").value,
 gratitude:+document.getElementById("f-gratitude").value,conflict:+document.getElementById("f-conflict").value,
 note:document.getElementById("f-note").value};
 if(!entries)entries=data.entries.map(x=>({date:x.date,connection:x.connection,calm:x.calm,gratitude:x.gratitude,conflict:x.conflict,note:x.note||""}));
 entries=entries.filter(x=>x.date!==e.date); entries.push(e);
 try{await analyze(); localStorage.setItem("ara1192-entries",JSON.stringify(entries));
  document.getElementById("msg").textContent=I18N[lang].ok;}
 catch(err){document.getElementById("msg").textContent=I18N[lang].err;}};
document.getElementById("reset").onclick=async()=>{entries=null;localStorage.removeItem("ara1192-entries");
 data=await (await fetch("/api/demo")).json(); render(); document.getElementById("msg").textContent="";};
apply();
if(entries&&entries.length){analyze().catch(()=>document.getElementById("msg").textContent=I18N[lang].err);}
else{fetch("/api/demo").then(r=>r.json()).then(d=>{data=d;apply();});}
</script></body></html>`
