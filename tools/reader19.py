"""Render a fully offline, authored oral-history edition from a verified projection."""
import json, random, sys
sys.dont_write_bytecode=True
from pathlib import Path
from lore19 import generate

def render(data):
    rng=random.Random(19)
    stars=''.join(f'<circle cx="{rng.randrange(1400)}" cy="{rng.randrange(210)}" r="{rng.choice([0.6,1,1.3])}" fill="#f3deb7" opacity="{rng.randrange(3,10)/10}"/>' for _ in range(165))
    return PAGE.replace('@@STARS@@',stars).replace('@@DATA@@',json.dumps(data,ensure_ascii=True,separators=(',',':')).replace('<',r'\u003c'))

PAGE=r"""<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>Orra · The oral histories</title>
<style>
*{box-sizing:border-box}body{margin:0;background:#f6f1e6;color:#242b2b;font:16px/1.55 system-ui,sans-serif}main,header,footer{max-width:1120px;margin:auto;padding:20px 4%}header,.spread,.bar{display:flex;align-items:center;justify-content:space-between;gap:12px;flex-wrap:wrap}
small,.tag{font:650 11px/1.5 system-ui;letter-spacing:.14em;text-transform:uppercase;color:#775335}header small{color:#25454a}button{background:transparent;border:1px solid #a69e8c;border-radius:6px;padding:9px 13px;font:inherit;color:inherit;cursor:pointer}button:focus-visible,summary:focus-visible{outline:3px solid #ce671f;outline-offset:3px}button:hover{border-color:#284e4e}button[aria-pressed=true]{background:#183c3f;color:#fff9e8;border-color:#183c3f}
#hero{background:#102932;position:relative;overflow:hidden;color:#fff3db}#hero svg{display:block;width:100%;height:clamp(210px,25vw,335px);object-fit:cover}h1,h2,h3,blockquote{font-family:Georgia,serif;font-weight:400}h1{font-size:clamp(38px,5vw,68px);line-height:1.04;letter-spacing:-.03em;margin:10px 0 15px}h2{font-size:clamp(27px,3vw,40px);margin:8px 0;line-height:1.2}h3{font-size:24px;line-height:1.12;margin:6px 0}p{margin:7px 0 13px}.caption{position:absolute;bottom:15px;left:5%;color:#e5c7a6}.deck{max-width:70ch;font-size:17px;color:#465b5b}
nav{display:grid;grid-template-columns:repeat(5,minmax(0,1fr));gap:5px;margin:24px 0}nav button{padding:10px 2px;font-size:13px}nav b{display:block;font:normal 22px Georgia}#cards{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(100%,290px),1fr));gap:14px;margin:18px 0}article{background:#fffaf0;border:1px solid #dcd1bc;border-top:3px solid #ad603d;padding:22px;border-radius:3px}article:nth-child(even){border-top-color:#427273}blockquote{font-size:clamp(21px,2vw,26px);line-height:1.44;margin:22px 0 16px;white-space:pre-line}details{border-top:1px solid #ccbea6;padding:12px 0}summary{cursor:pointer;color:#285d5c;font-weight:600}.role{overflow-wrap:anywhere}.role,footer{color:#586766;font-size:14px}#source{padding:18px;background:#e2ebe6;margin-top:18px;border-radius:6px}code{overflow-wrap:anywhere;font-size:12px}.change{font-size:15px;color:#78442b}.jump{font-size:14px;padding:6px;margin:3px}footer{border-top:1px solid #c8bda8}#intro{max-width:73ch}#back:disabled,#next:disabled{opacity:.35}#era{scroll-margin:20px}
@media(max-width:600px){header button{font-size:13px;padding:9px}#hero svg{height:170px}nav b{font-size:17px}nav button{font-size:11px}article{padding:17px}.caption{font-size:9px}header{padding:14px 4%}}
#lab{background:#183c3f;color:#fff4db;padding:18px;border-radius:8px;margin:18px 0}#lab summary,#lab small{color:#f6cb90}#lab label{display:block;padding:7px 0}#lab input{width:18px;height:18px;vertical-align:middle;accent-color:#e4b571}#lab select{max-width:100%;font:inherit;padding:5px;border-radius:5px}#lab button:hover{border-color:white}#lab blockquote{font-size:20px}#lab .result{padding:10px 0;border-top:1px solid #68817b}#lab p{max-width:70ch}#lab button{font-size:14px}
main,footer,#source,article,button,summary,p,code,details{overflow-wrap:anywhere;min-width:0}button{max-width:100%}.jump{max-width:calc(100% - 6px)}
</style>
<header><small>WorldBuilding　/　Orra</small><button id="mode" aria-pressed="false">Show author evidence</button></header>
<div id="hero"><svg viewBox="0 0 1400 330" preserveAspectRatio="xMidYMid slice" role="img" aria-label="An imagined relief convoy crossing a valley beneath a setting sun">
<defs><linearGradient id="sky" x2="0" y2="1"><stop stop-color="#09252e"/><stop offset=".46" stop-color="#40666b"/><stop offset=".75" stop-color="#dda171"/><stop offset="1" stop-color="#d58252"/></linearGradient><linearGradient id="sun" x2="0" y2="1"><stop stop-color="#f8eaca"/><stop offset="1" stop-color="#efa76c"/></linearGradient></defs>
<path fill="url(#sky)" d="M0 0h1400v330H0z"/>@@STARS@@
<circle cx="868" cy="158" r="95" fill="url(#sun)"/><circle cx="725" cy="84" r="14" fill="#fed8ab"/>
<path d="M0 121L131 150 280 96 465 178 580 145 655 188 764 156 815 174 885 167 965 196 1120 107 1230 170 1400 91V330H0" fill="#95604e"/>
<path d="M0 128L164 163 257 145 395 205 465 182 616 222 690 211 954 224 1165 139 1230 170 1400 108V330H0" fill="#613f3a"/>
<path d="M0 151L182 189 421 219 645 231 973 226 1190 187 1400 146V330H0" fill="#c87e54"/>
<path d="M0 178L140 201 610 238 837 242 1074 210 1280 214 1400 180V330H0" fill="#995438"/>
<path fill="#f2bc7c" d="M932 226Q500 241 806 257T1100 330H912Q958 293 685 267T932 226"/>
<g fill="#20363a"><path d="M0 125L185 202 379 235 488 268 710 284 836 330H0M1400 163L1220 211 1096 239 936 257 1308 330H1400"/>
<path d="M1080 226v-19h9v-53h3v53h8v19m-4-55 19-13-4 18zM1054 229a13 13 0 0 1 26 0m-65 4a18 18 0 0 1 36 0"/>
<g id="truck"><rect x="735" y="243" width="31" height="10" rx="3"/><path d="M728 253v-6l4-3h4v9z"/><circle cx="733" cy="253" r="3"/><circle cx="758" cy="253" r="3"/><circle cx="763" cy="253" r="3"/></g>
<use href="#truck" transform="translate(-49 -5)"/><path d="M0 247L161 244 400 289 695 330H0" fill="#102932"/></g>
</svg><small class="caption">Valley route　·　Artist’s interpretation</small></div>
<main><small>Oral histories　/　Fiction from a simulation</small><h1 id="title"></h1><p class="deck" id="subtitle"></p>
<nav id="tabs" aria-label="Years since the shipment"></nav>
<section id="era" aria-live="polite"><small id="stage"></small><h2 id="eraTitle"></h2><p id="intro"></p><div id="cards"></div></section>
<div class="bar"><button id="back">← Earlier</button><button id="next">Later →</button></div>
<details id="lab"><summary>Try a different history · what survives?</summary>
<p>Keep the same shipment and the same three witnesses. Change which traditions pass between generations. This experiment runs alongside the original story above.</p>
<label><input id="oral" type="checkbox" checked> The keeper’s song is taught to children</label>
<label><input id="book" type="checkbox" checked> The joiner’s family keeps the hinge book</label>
<label>Later discovery <select id="find"><option value="">No records found</option><option value="ticket">The clerk’s testimony</option><option value="gauge">The keeper’s account</option><option value="tap">The carpenter’s account</option></select></label>
<label>Year of discovery <select id="found"><option>100</option><option>300</option><option selected>800</option></select></label>
<div id="alternate" aria-live="polite"></div><button id="resetlab">Restore both traditions</button></details>
<section id="source" hidden><h2>Simulation record</h2><p>The event values below come from the simulated ledgers. Every speaker, motive and retelling is invented. Later versions never alter these values.</p><div id="ledger"></div></section>
</main><footer>R019 · An oral-history experiment. The dates mark fictional retellings. They are not a forecast of the rate at which communities forget.</footer>
<script id="data" type="application/json">@@DATA@@</script>
<script>
const $=id=>document.getElementById(id),d=JSON.parse($('data').textContent),people=new Map(d.characters.map(c=>[c.id,c])),events=new Map(d.events.map(e=>[e.id,e])),all=new Map();
d.eras.forEach((e,i)=>e.accounts.forEach(a=>all.set(a.id,[a,i])));
let ix=0,author=false;
const mk=(tag,text,cls)=>{let x=document.createElement(tag);x.textContent=text;if(cls)x.className=cls;return x};
$('title').textContent=d.title;$('subtitle').textContent=d.subtitle;
function go(i,focus=false){ix=i;draw();if(focus)$('era').scrollIntoView()}
function links(node,label,ids){if(!ids.length)return;node.append(mk('p',label,'tag'));for(const id of ids){const [a,i]=all.get(id),b=mk('button',people.get(a.speaker).name+' · '+a.title,'jump');b.onclick=()=>{go(i);document.getElementById('voice-'+id).scrollIntoView()};node.append(b)}}
function draw(){
 const e=d.eras[ix];$('tabs').replaceChildren(...d.eras.map((v,i)=>{const b=mk('button',v.year?'years':'witnesses');b.prepend(mk('b',v.year?'+'+v.year:'Now'));b.setAttribute('aria-pressed',i===ix);b.onclick=()=>go(i);return b}));
 $('mode').setAttribute('aria-pressed',author);$('mode').textContent=author?'Hide author evidence':'Show author evidence';
 $('stage').textContent=e.stage;$('eraTitle').textContent=e.title;$('intro').textContent=e.summary;
 $('cards').replaceChildren(...e.accounts.map(a=>{
 const c=people.get(a.speaker),box=mk('article','');box.id='voice-'+a.id;
 box.append(mk('small',c.role),mk('h3',c.name),mk('div',a.title,'role'),mk('blockquote',a.text));
 const v=mk('details','');v.append(mk('summary','About the speaker'),mk('p',c.personality));box.append(v);
 if(author){
 box.append(mk('small',a.grade),mk('p',a.change,'change'),mk('p','Access · '+c.scope,'role'));
 links(box,'Earlier accounts',a.parents);links(box,'Conflicting versions',a.conflicts);
 for(const id of a.events){const ev=events.get(id),b=mk('button','Day '+ev.day+' · '+ev.title,'jump');b.onclick=()=>{const t=$('ev-'+id);t.open=true;t.scrollIntoView()};box.append(b)}
 }return box
 }));
 $('back').disabled=ix===0;$('next').disabled=ix===d.eras.length-1;$('source').hidden=!author
}
function experiment(){
 const available=new Set(),target=$('alternate');target.replaceChildren();
 const found=$('find').value,year=Number($('found').value);
 for(const era of d.eras){
  const keep=era.accounts.filter(a=>a.parents.every(id=>available.has(id))&&(a.id!=='song'||$('oral').checked)&&(a.id!=='margin'||$('book').checked));
  keep.forEach(a=>available.add(a.id));
  const row=mk('div','','result');
  row.append(mk('small',era.year?'Year '+era.year:'First witnesses'),mk('p',keep.length?keep.map(a=>a.title).join(' · '):'No account passes through the surviving traditions.'));
  if(era.year===300&&keep.length===0&&($('book').checked||$('oral').checked))row.append(mk('p','The well story needs both the water song and the story of a traveler. Its two strands never meet.'));
  if(found&&era.year===year){
   const a=all.get(found)[0];
   row.append(mk('small','Recovered separately · '+people.get(a.speaker).name),mk('blockquote',a.text),mk('p','The discovery restores one person’s testimony. Its errors survive too. It cannot retroactively create missing tellings.'));
  }
  target.append(row)
 }
 const survived=available.has('stones');
 target.append(mk('p',survived?'The six-stone game survives through the festival story.':'The six-stone game has no surviving path in this model.'));
 if(found)target.append(mk('p','At year 800 a separate written version is also available. Compare its claims with the author evidence.'));
}
for(const id of ['book','oral','find','found'])$(id).onchange=experiment;
$('resetlab').onclick=()=>{$('oral').checked=$('book').checked=true;$('find').value='';$('found').value='800';experiment()};experiment();
$('ledger').replaceChildren(...d.events.map(e=>{const b=mk('details','');b.id='ev-'+e.id;b.append(mk('summary','Day '+e.day+' · '+e.place+' · '+e.title));for(const f of e.facts)b.append(mk('div',f.pointer+' = '+JSON.stringify(f.value),'role'));return b}));
$('ledger').append(mk('p','Replay · '+JSON.stringify(d.query)),mk('code','Projection SHA-256 · '+d.projection_sha256));
$('back').onclick=()=>go(ix-1,true);$('next').onclick=()=>go(ix+1,true);$('mode').onclick=()=>{author=!author;draw()};draw()
</script></html>"""
if __name__=='__main__':
    source,dest=map(Path,sys.argv[1:])
    data=generate(json.loads(source.read_text()))
    (dest/'lore19.json').write_text(json.dumps(data,ensure_ascii=False,indent=2)+'\n')
    (dest/'WorldBuilding-R019-Lore.html').write_text(render(data))
