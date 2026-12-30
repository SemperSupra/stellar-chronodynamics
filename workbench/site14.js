function utilities(){
 const site=wb.sites[current.id],st=state(),idx=st.route??site.best;
 st.route=idx;
 const r=site.routes[idx],run=r.scenarios[st.n],day=run.days[st.i],h=run.history[st.i],alt=site.routes[1-idx].scenarios[st.n];
 const fmt=x=>Number(x.toFixed(2));
 put('environment',site.terrain+' · founding flux '+Number(site.flux.toPrecision(3))+' × Earth');
 $('route').replaceChildren(...site.routes.map((v,k)=>new Option(v.name+' · '+v.km+' km · '+v.climb_m+' m ascent',k)));
 $('route').value=idx;
 put('balance','Day '+day.day+' · '+fmt(day.solar)+' kWh solar · '+fmt(day.energy)+' kWh stored · '+fmt(day.water)+' L in reserve');
 put('loss','Five-day unmet demand: '+fmt(run.shortage)+' L water, '+fmt(run.unserved)+' kWh power. Other route: '+fmt(alt.shortage)+' L, '+fmt(alt.unserved)+' kWh.');
 let panel=$('outcomes');
 if(!panel){panel=make('div','');panel.id='outcomes';$('balance').before(panel)}
 panel.replaceChildren();
 const ref=r.scenarios['60'].days[st.i];
 const other=alt.days[st.i];
 const heading=make('h3','Day '+day.day+' · Where people went');
 const line=make('div','');line.style='display:grid;grid-template-columns:repeat(3,1fr);gap:6px;margin-bottom:10px';
 for(const [field,label] of [['colony','Residents'],['transit','In transit'],['refuge','At refuge']]){
  const cell=make('div','');cell.style='background:#0b1c2a;border-radius:8px;padding:8px;text-align:center';
  const num=make('strong',day[field]);num.id='count-'+field;num.style='display:block;font-size:23px;color:#62e2ce';
  cell.append(num,make('small',label));line.append(cell)
 }
 const detail=make('div',day.workers+' workers · '+day.produced+' units made today · '+day.goods+' in stock');detail.id='outputGoods';
 const comparison=make('small','At damage 60 on this route: '+ref.colony+' residents, '+ref.goods+' goods. Other route at damage '+st.n+': '+other.colony+' residents, '+other.goods+' goods.');
 const why=make('details','');why.append(make('summary','Follow the migration and production decisions'));
 for(const v of run.days.slice(0,st.i+1)){
   const events=[];
   if(v.arrived)events.push(v.arrived+' arrived at refuge');
   if(v.shortage||v.unserved)events.push(v.shortage+' L water and '+v.unserved+' kWh unmet');
   if(v.departed)events.push(v.departed+' departed');
   events.push(v.produced+' units produced');
   why.append(make('p','Day '+v.day+' · '+events.join(' · ')))
 }
 why.append(make('small','Fictional rule: after two consecutive shortfalls one resident leaves per stressed day while at least one stays. Transit lasts one day. Refuge support is external. Production uses spare energy after hauling. No births or deaths in this branch.'));
 panel.append(heading,line,detail,comparison,why);
 put('policy',h.policy+' · '+h.trigger+' · '+h.streak+' day'+(h.streak===1?'':'s'));
 put('story',h.policy==='Emergency council'?'The council keeps emergency authority until two consecutive days of full supply.':h.policy==='Watch'?'The quartermaster posts daily reserves. A second consecutive shortfall will transfer authority to the emergency council.':'The settlement runs under its ordinary charter.');
 $('policyLog').replaceChildren(...run.history.slice(0,st.i+1).map(e=>make('li','Day '+e.day+' · '+e.previous+' → '+e.policy+' · '+e.trigger)));
}
$('route').onchange=()=>{state().route=Number($('route').value);draw()};
