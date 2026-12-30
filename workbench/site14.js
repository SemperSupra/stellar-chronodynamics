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
 put('policy',h.policy+' · '+h.trigger+' · '+h.streak+' day'+(h.streak===1?'':'s'));
 put('story',h.policy==='Emergency council'?'The council keeps emergency authority until two consecutive days of full supply.':h.policy==='Watch'?'The quartermaster posts daily reserves. A second consecutive shortfall will transfer authority to the emergency council.':'The settlement runs under its ordinary charter.');
 $('policyLog').replaceChildren(...run.history.slice(0,st.i+1).map(e=>make('li','Day '+e.day+' · '+e.previous+' → '+e.policy+' · '+e.trigger)));
}
$('route').onchange=()=>{state().route=Number($('route').value);draw()};
