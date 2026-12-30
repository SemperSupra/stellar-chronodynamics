const key17='wb18:'+wb.model, fields17=['id','peer','route','shock','beds','day','action'];
function checked17(x){
 if(!x||Object.keys(x).sort().join()!=='action,model,query,reason,schema'||x.schema!=='guide18'||x.model!==wb.model||
 !['proposal','applied','reversed'].includes(x.action)||typeof x.reason!=='string'||!x.reason.trim()||x.reason.length>500||
 !x.query||Object.keys(x.query).sort().join()!==[...fields17].sort().join()||!['bed','water','power'].includes(x.query.action))throw Error();
 relief18(wb.sites,wb.cases,x.query);
 return x
}
const same17=(a,b)=>a&&b&&a.reason===b.reason&&fields17.every(f=>a.query[f]===b.query[f]);
function step17(prev,x){
 if(x.action==='proposal')return !prev||prev.action!=='applied';
 return same17(prev,x)&&prev.action===(x.action==='applied'?'proposal':'applied')
}
let head17=null,history17=[],valid17=true;
function audit17(){
 $('archive17').onclick=()=>download17('decisions17',history17);
 $('audit17').replaceChildren(...history17.map(x=>make('li',x.action+' · '+x.query.id+' + '+x.query.peer+' · day '+x.query.day+' · route '+x.query.route+' · damage '+x.query.shock+' · beds '+x.query.beds+' · '+x.query.action+' · '+x.reason)));
 const last=history17.at(-1);
 $('recall17').disabled=!last;
 $('apply17').disabled=last?.action!=='proposal';
 $('undo17').disabled=last?.action!=='applied';
 $('save17').disabled=!valid17||last?.action==='applied';
}
try{
 head17=localStorage.getItem(key17);
 const entries=JSON.parse(head17??'[]');
 if(!Array.isArray(entries)||entries.length>300)throw Error();
 for(const x of entries){if(!step17(history17.at(-1),checked17(x)))throw Error();history17.push(x)}
}catch{history17=[];valid17=false;put('status17','Storage unavailable or invalid. Export your preview instead.')}
audit17();
for(let day=10;day<=69;day++)$('day17').add(new Option(day,day));
function draft17(){
 const s=state();
 return s.relief??={peer:current.id==='Niv-2'?'Niv-3':'Niv-2',beds:1,day:19,seek:19,aid:'water',extra:0,reason:''}
}
function query17(){
 const d=draft17();
 return {id:current.id,peer:d.peer,route:state().route,shock:state().n,beds:d.beds,day:d.day,action:d.extra?d.aid:"none"}
}
function download17(name,obj){
 const a=make('a','');a.href=URL.createObjectURL(new Blob([JSON.stringify(obj)],{type:'application/json'}));a.download=name+'.json';a.click();setTimeout(()=>URL.revokeObjectURL(a.href),1000)
}
function display17(){
 const d=draft17(),q=query17(),ids=[q.id,q.peer],last=history17.at(-1);
 $('peer17').replaceChildren(...atlas.records.filter(x=>x.id!==current.id).map(x=>new Option(x.site+' · '+x.id,x.id)));
 for(const [id,k] of [['peer','peer'],['base','beds'],['aid18','aid'],['day','day'],['seek','seek'],['why','reason']])$(id==='aid18'?id:id+'17').value=d[k];
 const run=action=>relief18(wb.sites,wb.cases,{...q,action}),base=run("none"),plus=run(d.aid),days=d.extra?plus:base,r=days[d.seek-10];
 const matched=same17(last,{query:{...q,action:d.aid},reason:d.reason});
 const label=d.extra?(matched&&last.action==='applied'?'Applied':'Preview'):'Baseline';
 put('now17',d.seek+' · '+label);
 const left=welfare18(base),right=welfare18(plus),today=(d.extra?right:left).byDay[d.seek-10];
 const grid=$('metrics18');
 grid.style='display:grid;grid-template-columns: minmax(0,1fr) auto auto;gap:6px 12px;font-size:13px;background:#102e3e;padding:12px;border-radius:10px;margin-bottom:12px';
 grid.replaceChildren(make('strong','60-day outcomes'),make('strong','Base'),make('strong',d.aid));
 for(const [field,title] of [['deprived','Shortage exposure · person-days'],['hostExposure','At host · person-days'],['displaced','Nights away · person-nights'],['recovered','Recovery day'],['waterGap','Water shortfall · L'],['powerGap','Power shortfall · kWh'],['goods','Goods made']]){
  const val=v=>v??'—';
  const after=make('strong',val(right[field]));after.style.color='#62e2ce';
  grid.append(make('span',title),make('span',val(left[field])),after)
 }
 const detail=r.cargoRefused?'Shipment refused. Insufficient fuel.':r.sentWater||r.sentEnergy?'Dispatched '+(r.sentWater?r.sentWater+' L':r.sentEnergy+' kWh')+' · arrives day '+(r.day+1):r.deliveredWater||r.deliveredEnergy?'Delivered '+(r.deliveredWater?r.deliveredWater+' L':r.deliveredEnergy+' kWh')+' · lost to overflow '+r.waterSpill+' L / '+r.energySpill+' kWh':'No freight movement';
 put('cargo18',detail+' · fuel '+r.fuel+'/8 · depot '+r.depotWater+' L / '+r.depotEnergy+' kWh. Today '+today.deprived+' people exposed, '+today.displaced+' away tonight.');
 put('host17','Host · '+r.residents+' residents + '+r.guests+' guests at start · '+r.beds+' beds · '+r.water+' L · '+r.energy+' kWh · priority '+r.priority);
 $('time17').replaceChildren(...days.map(t=>{
  const bar=make('span',''),rows=Object.values(t.origins);
  bar.style.flex='1';bar.style.background=rows.some(x=>x.blocked)?'#ffbc83':rows.some(x=>x.outbound)?'#62e2ce':'#24435a';
  if(t===r)bar.style.outline='2px solid white';return bar
 }));
 $('rows17').replaceChildren(...ids.map(id=>{
  const o=r.origins[id],box=make('div','');box.style='margin:8px 0;padding:9px;background:#142e40;border-radius:8px';
  box.append(make('strong',id+' · '+(o.returnBlocked?'Return delayed':o.blocked?'Refused':o.outbound?'Admitted':o.inbound?'Returning':'No request')),make('div',o.home+' home · '+o.away+' hosted · '+(o.outbound+o.inbound)+' traveling · '+o.goods+' goods'),make('small',o.reason));return box
 }));
 const count=(arr,k)=>arr.reduce((s,v)=>s+ids.reduce((n,id)=>n+v.origins[id][k],0),0);
 put('effect17','Across 60 days, baseline → '+d.aid+' on day '+q.day+' · refusals '+count(base,'blocked')+' → '+count(plus,'blocked')+' · goods '+count(base,'produced')+' → '+count(plus,'produced')+'.');
 $('contest17').onclick=()=>{const t=days.slice(d.seek-9).concat(days.slice(0,d.seek-9)).find(t=>ids.every(id=>t.origins[id].requested));if(t){d.seek=t.day;display17()}else put('status17','No simultaneous requests.')};
 $('json17').onclick=()=>download17('welfare18',{model:wb.model,query:q,days,welfare:welfare18(days)});
}
function proposal17(action='proposal'){
 return checked17({schema:'guide18',model:wb.model,query:{...query17(),action:draft17().aid},reason:draft17().reason,action})
}
async function store17(action){
 if(!navigator.locks)return put('status17','Browser locks unavailable. Export a proposal for review.');
 const before=JSON.stringify([query17(),draft17().reason]);
 try{await navigator.locks.request(key17,()=>{
 if(before!==JSON.stringify([query17(),draft17().reason]))return put('status17','Selection changed. Review before retrying.');
 write18(action)
 })}catch{put('status17','Could not acquire the writer lock. Export the proposal.')}
}
function write18(action){
 try{
  if(!draft17().extra)return put('status17','Preview the selected intervention first.');
  const x=proposal17(action);
  if(!valid17||localStorage.getItem(key17)!==head17)return put('status17','Storage unavailable or changed. Reopen before editing.');
  if(!step17(history17.at(-1),x))return put('status17','Recall the latest decision before applying or reversing.');
  if(action==='proposal'&&same17(history17.at(-1),x)&&history17.at(-1).action==='proposal')return put('status17','Already saved.');
  if(history17.length>=300||(history17.length>=298&&action==='proposal'))return put('status17','History full. Export guidance.');
  const raw=JSON.stringify([...history17,x]);localStorage.setItem(key17,raw);
  head17=raw;history17.push(x);audit17();
  draft17().extra=Number(action!=='reversed');display17();put('status17','Saved · '+action+' · '+x.query.id+' + '+x.query.peer+' · day '+x.query.day)
 }catch{put('status17','Enter a reason and check local storage. No change saved.')}
}
function recall17(x,imported=false){
 checked17(x);const q=x.query,t=$('a13time'),r=records.get(q.id);
 if(+t.value<r.year){t.value=r.year;t.dispatchEvent(new Event('input'))}
 $('a13site').value=q.id;$('a13site').dispatchEvent(new Event('change'));
 Object.assign(state(),{n:q.shock,route:q.route,relief:{peer:q.peer,beds:q.beds,day:q.day,aid:q.action,seek:q.day,extra:Number(imported||x.action!=='reversed'),reason:x.reason}});
 draw();put('status17',imported?'Imported for preview only.':'Recalled · '+x.action)
}
for(const [id,k] of [['base','beds'],['aid18','aid'],['peer','peer'],['day','day'],['seek','seek']]){
 $(id==='aid18'?id:id+'17').oninput=e=>{const d=draft17();d[k]=(k==='peer'||k==='aid')?e.target.value:+e.target.value;display17()}
}
$('why17').oninput=e=>{draft17().reason=e.target.value;display17()};
$('change17').onclick=()=>{draft17().seek=draft17().day;display17()};
$('preview17').onclick=()=>{draft17().extra=1;$('change17').click()};
$('original17').onclick=()=>{draft17().extra=0;display17()};
for(const [id,action] of [['save','proposal'],['apply','applied'],['undo','reversed']])$(id==='aid18'?id:id+'17').onclick=()=>store17(action);
$('recall17').onclick=()=>recall17(history17.at(-1));
$('export17').onclick=()=>{try{download17('guidance17',proposal17())}catch{put('status17','Enter a reason first.')}};
$('read17').onclick=()=>$('file17').click();
$('file17').onchange=async e=>{try{const f=e.target.files[0];if(f.size>16384)throw Error();recall17(JSON.parse(await f.text()),true)}catch{put('status17','Invalid or stale guidance. Nothing imported.')}finally{e.target.value=''}};
