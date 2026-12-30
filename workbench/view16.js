function showSeason(){
 const st=state(),site=wb.sites[current.id],beds=st.beds??2,i=st.cursor??13;
 const rows=season16(site,st.route,wb.cases[st.n],beds),r=rows[i],last=rows.at(-1);
 $('beds').value=beds;$('cursor').value=r.day;
 put('date16','Day '+r.day+' · '+(r.day<18?'Before outage':r.day<=23?'Supply outage':'Supply restored'));
 put('res16',r.home+' home · '+(r.inbound+r.outbound)+' traveling · '+r.away+' hosted');
 put('move16',(r.outbound?'One leaves for shelter. ':r.inbound?'One heads home. ':r.blocked?'Departure refused. ':'')+r.reason+'.');
 put('ledger16','Home · '+r.water+' L / '+r.energy+' kWh · '+r.produced+' goods made today');
 put('host16','Host · '+r.awayWater+' L / '+r.awayEnergy+' kWh · '+r.away+' of '+beds+' beds occupied');
 put('loss16','Unmet today · Home '+r.shortage+' L / '+r.unserved+' kWh · Host '+r.awayShortage+' L / '+r.awayUnserved+' kWh');
 const chart=$('chart16');chart.replaceChildren();
 const add=(name,attrs)=>{const e=document.createElementNS('http://www.w3.org/2000/svg',name);for(const [k,v] of Object.entries(attrs))e.setAttribute(k,v);chart.append(e)};
 const x=j=>5+j*5;
 add('rect',{x:42.5,y:0,width:30,height:90,fill:'#85462e',opacity:.65});
 for(const [field,color] of [['water','#67ecd1'],['awayWater','#eec16a']]){
  add('polyline',{points:rows.map((d,j)=>x(j)+','+(84-2*d[field])).join(' '),fill:'none',stroke:color,'stroke-width':2,'stroke-dasharray':field==='water'?'none':'4 2'})
 }
 add('line',{x1:x(i),x2:x(i),y1:0,y2:90,stroke:'white'});
 const sum=k=>rows.reduce((n,d)=>n+d[k],0);
 put('end16','Through day 69 · '+sum('outbound')+' departures, '+sum('inbound')+' return trips, '+sum('blocked')+' refusals. '+last.home+' at home, '+last.goods+' goods made.');
 const log=$('log16');log.replaceChildren();
 rows.forEach((v,j)=>{
  if(!(v.inbound||v.outbound||v.blocked||[18,23,24].includes(v.day)))return;
  const li=make('li',''),btn=make('button','Day '+v.day);
  btn.onclick=()=>{st.cursor=j;showSeason();$('cursor').focus()};
  li.append(btn,' '+(v.inbound?'Return':v.outbound?'Evacuate':v.blocked?'Refused':v.day===24?'Restart':'Outage')+' · '+v.reason);log.append(li)
 });
 $('download16').onclick=()=>{
  const a=make('a','');a.href=URL.createObjectURL(new Blob([JSON.stringify({model:wb.model,id:current.id,route:st.route,shock:st.n,beds,days:rows})],{type:'application/json'}));
  a.download='season-'+current.id+'.json';a.click();setTimeout(()=>URL.revokeObjectURL(a.href),1000)
 };
}
$('cursor').oninput=()=>{state().cursor=+$('cursor').value-10;showSeason()};
$('beds').onchange=()=>{state().beds=+$('beds').value;showSeason()};
