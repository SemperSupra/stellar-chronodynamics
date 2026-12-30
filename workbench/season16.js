// Parallel counterfactual from founding stocks. Do not copy R015's external refuge.
function season16(site,idx,caseObj,capacity=2){
 if(![0,1].includes(idx)||![0,1,2,3].includes(capacity)||caseObj.opening.population!==4||caseObj.days.length!==5)throw Error('Unsupported scenario');
 const rows=[],s={home:4,away:0,water:36,energy:28,awayWater:36,awayEnergy:28,goods:0,stress:0,safe:0};
 let damage=0;
 for(let day=10;day<=69;day++){
  damage=day<=14?caseObj.days[day-10].society.state.damage:Math.max(0,damage-10);
  const b=resources16(s,site.flux,site.routes[idx].haul,damage,day);
  const m=migration16(s,b,capacity),bad=b.shortage||b.unserved;
  Object.assign(s,b,{stress:bad?s.stress+1:0,safe:bad?0:s.safe+1,goods:s.goods+b.produced});
  rows.push({...s,...m,day,damage,home:s.home-m.outbound,away:s.away-m.inbound});
  // Overnight travelers leave after consumption and join before the next allocation.
  s.home+=m.inbound-m.outbound;s.away+=m.outbound-m.inbound;
 }
 return rows;
}
