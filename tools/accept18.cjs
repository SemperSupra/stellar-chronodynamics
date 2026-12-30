'use strict';
// Evaluate the two public functions, then independently reconcile every flow.
// Synthetic observations are counts over designed cases, not probabilities.
const assert=require('node:assert/strict');
const fs=require('node:fs'),vm=require('node:vm'),path=require('node:path');
const read=f=>fs.readFileSync(f,'utf8');
const input=f=>JSON.parse(read(path.join(process.argv[2]||'out',f+'.json')));
const source=['resources16','migration16','relief17','relief18','welfare18']
  .map(f=>read(path.join(__dirname,'../workbench',f+'.js'))).join('\n');
const {relief18,welfare18}=vm.runInNewContext(source+'\n({relief18,welfare18})',{});
const sites=input('sites'),cases=input('cases'),ids=Object.keys(sites).sort();
assert.equal(ids.length,34);
const original=JSON.stringify([sites,cases]);
const actions=['none','bed','water','power'];
const metrics=['deprived','displaced','hostExposure','goods','waterGap','powerGap'];
const totals={scenarios:0,days:0,contests:0,trips:0,cargoArrivals:0,returnRefusals:0,cargoRefusals:0};
const stats=Object.fromEntries(actions.map(act=>[act,{
  lowerExposure:0,higherExposure:0,changedDisplacement:0,changedGoods:0,recovered:0,
  cargoDelivered:0,cargoRefused:0,fuelExhausted:0
}]));
let context;

// Balance identities and capacity limits; guests pay consumption before leaving.
function ledger(before,row,people,online,sun,load,price,workshop) {
  assert.equal(row.solar,sun);
  assert.equal(row.load,load);
  const net=before.energy+sun-load;
  assert.equal(row.unserved,Math.max(0,-net));
  const trip=online && net>=price && before.water-6*people<=12;
  assert.equal(row.haul,trip?price:0);
  const water=before.water-6*people+(trip?24:0);
  assert.equal(row.water,Math.max(0,water));
  assert.equal(row.shortage,Math.max(0,-water));
  const usable=Math.max(0,net)-(trip?price:0);
  const production=workshop && water>=0 ? Math.min(people>>1,Math.floor(usable/3)) : 0;
  if(workshop) {
    assert.equal(row.produced,production);
    assert.equal(row.goods,before.goods+production);
  }
  assert.equal(row.spill,Math.max(0,usable-3*production-64));
  assert.equal(row.energy,Math.min(64,usable-3*production));
}
function verify(q,sample) {
  const keys=[q.id,q.peer].sort();
  const rows=relief18(sites,cases,Object.freeze(q));
  assert.equal(rows.length,60);
  assert.deepEqual(rows,relief18(sites,cases,{...q,id:q.peer,peer:q.id}));
  const w=welfare18(rows);
  assert.equal(w.byDay.length,60);
  const init={home:4,away:0,outbound:0,inbound:0,energy:28,water:36,goods:0,stress:0,safe:0};
  let prior={...init,origins:{[q.id]:init,[q.peer]:init},fuel:8,
    depotWater:24,depotEnergy:24,sentWater:0,sentEnergy:0};
  const sums=Object.fromEntries(metrics.map(m=>[m,0]));
  let turn=0,lastBad=23;
  for(let i=0;i<60;i++){
    const day=i+10,r=rows[i],online=day<18||day>23;
    context={q,day};
    assert.equal(r.day,day);
    assert.deepEqual(Object.keys(r.origins).sort(),keys);
    assert.equal(r.beds,q.beds+Number(day>=q.day&&q.action==='bed'));
    const damage=day<15?cases[q.shock].days[i].society.state.damage:Math.max(0,prior.damage-10);
    assert.equal(r.damage,damage);

    const requested=q.day===day && ['water','power'].includes(q.action);
    const sent=requested&&prior.fuel>=2;
    let fuel=prior.fuel-(sent?2:0);
    assert.equal(r.cargoRefused,Number(requested&&!sent));
    const opening={};
    for(const [kind,cap,act] of [['Water',36,'water'],['Energy',64,'power']]){
      const key=kind.toLowerCase(),stock=prior[key]+prior['sent'+kind];
      assert.equal(r['sent'+kind],sent&&q.action===act?24:0);
      assert.equal(r['depot'+kind]+r['sent'+kind],prior['depot'+kind]);
      assert.equal(r['delivered'+kind],prior['sent'+kind]);
      assert.equal(r[key+'Spill'],Math.max(0,stock-cap));
      opening[key]=Math.min(cap,stock);
    }
    let guests=0,departures=0,exposed=0,homeAtNight=0,goods=0;
    let waterGap=r.shortage,powerGap=r.unserved;
    const pending=[];
    for(const id of keys){
      const o=r.origins[id],p=prior.origins[id],site=sites[id];
      const residents=p.home+p.inbound,visitors=p.away+p.outbound;
      guests+=visitors;
      const solar=online?Math.round(Math.min(48,24*site.flux)*(1-damage/100)):0;
      const load=8+Math.ceil(6*Math.abs(Math.log2(site.flux)))+2*residents;
      ledger(p,o,residents,online,solar,load,site.routes[q.route].haul,true);
      const bad=o.shortage+o.unserved>0;
      exposed+=bad?residents:0;
      goods+=o.goods;
      homeAtNight+=o.home;
      waterGap+=o.shortage;
      powerGap+=o.unserved;
      assert.equal(o.stress,bad?p.stress+1:0);
      assert.equal(o.safe,bad?0:p.safe+1);
      assert.equal(o.requested,Number(o.stress>=2&&residents>1));
      if(o.requested) pending.push(id);
      const eligible=visitors>0&&o.safe>=3&&o.water>=6&&o.energy>=2;
      assert.equal(o.returnBlocked,Number(eligible&&!fuel));
      assert.equal(o.inbound,Number(eligible&&fuel>0));
      fuel-=o.inbound;
      departures+=o.inbound;
      assert.equal(o.away,visitors-o.inbound);
      assert.equal(o.home,residents-o.outbound);
      assert.equal(o.home+o.away+o.inbound+o.outbound,4);
      assert(o.home>=1&&o.away>=0);
      if(sample)totals.returnRefusals+=o.returnBlocked;
    }
    assert.equal(r.residents,2);
    assert.equal(r.guests,guests);
    ledger(opening,r,guests+2,online,online?20:0,10+2*guests,4,false);
    const free=r.beds-guests+departures;
    const supported=r.unserved||r.shortage?0:Math.min(free,Math.floor(r.energy/2),Math.floor(r.water/6));
    const admitted=Math.min(pending.length,supported,fuel);
    assert.equal(r.priority,keys[turn%2]);
    assert(admitted>=0&&admitted<=free);
    assert.equal(r.reservedWater,6*admitted);
    assert.equal(r.reservedEnergy,2*admitted);
    assert.equal(r.fuel,fuel-admitted);
    assert.equal(r.fuelUsed,prior.fuel-r.fuel);
    assert.equal(r.fuelUsed,2*Number(sent)+admitted+departures);
    if(pending.length===2&&admitted===1){
      if(sample)totals.contests++;
      if(turn%2) pending.reverse();
      turn++;
    }
    for(const id of keys){
      const o=r.origins[id];
      assert.equal(o.outbound,Number(pending.slice(0,admitted).includes(id)));
      assert.equal(o.blocked,o.requested-o.outbound);
    }
    const hostExposure=r.shortage||r.unserved?2+guests:0;
    const expected={day,deprived:hostExposure+exposed,displaced:8-homeAtNight,
      hostExposure,goods,waterGap,powerGap};
    for(const [key,value] of Object.entries(expected))assert.equal(w.byDay[i][key],value,key);
    for(const key of metrics)sums[key]+=expected[key];
    if(day>=24 && (expected.deprived||expected.displaced))lastBad=day;
    if(sample){
      totals.days++;
      totals.trips+=admitted+departures;
      totals.cargoRefusals+=r.cargoRefused;
      totals.cargoArrivals+=Number(r.deliveredWater+r.deliveredEnergy>0);
    }
    prior=r;
  }
  sums.goods=w.byDay.at(-1).goods;
  sums.recovered=lastBad+7<=69?lastBad+7:null;
  for(const [key,value] of Object.entries(sums)) assert.equal(w[key],value,key);
  return {rows,...sums};
}

function compare(q,sample) {
  const base=verify({...q,action:'none'},sample);
  for(const action of actions){
    const v=action==='none'?base:verify({...q,action},sample);
    assert.deepEqual(v.rows.slice(0,q.day-10),base.rows.slice(0,q.day-10));
    if(!sample)continue;
    totals.scenarios++;
    const s=stats[action];
    s.lowerExposure+=Number(v.deprived<base.deprived);
    s.higherExposure+=Number(v.deprived>base.deprived);
    s.changedDisplacement+=Number(v.displaced!==base.displaced);
    s.changedGoods+=Number(v.goods!==base.goods);
    s.recovered+=Number(v.recovered!==null);
    s.cargoDelivered+=Number(v.rows.some(r=>r.deliveredWater+r.deliveredEnergy>0));
    s.cargoRefused+=Number(v.rows.some(r=>r.cargoRefused));
    s.fuelExhausted+=Number(v.rows.at(-1).fuel===0);
    if(q.id==='Niv-2'&&q.route===0&&q.shock===100&&q.beds===1){
      const {rows,...summary}=v;
      console.log('Story',q.id,q.peer,action,summary);
    }
  }
}
try {
  for(const [i,id] of ids.entries())for(const route of [0,1])for(const shock of [0,60,100])
    for(const beds of [1,3])compare({id,peer:ids[(i+1)%ids.length],route,shock,beds,day:19},true);
  for(let day=10;day<=69;day++)compare({id:'Niv-3',peer:'Niv-2',route:0,shock:100,beds:1,day},false);
  // Hard boundary checks outside the counted sweep. Fuel may run out before the
  // requested dispatch. A last-day shipment can travel but cannot arrive.
  const final={id:'Niv-3',peer:'Niv-2',route:0,shock:100,day:69,action:'water'};
  const refused=verify({...final,beds:3},false).rows.at(-1);
  assert.equal(refused.cargoRefused,1);
  assert.equal(refused.depotWater,24);
  const overnight=verify({...final,beds:0},false).rows.at(-1);
  assert.equal(overnight.sentWater,24);
  assert.equal(overnight.deliveredWater,0);
  assert.equal(overnight.depotWater,0);
  console.log('PASS exhausted fuel refusal and final-day undelivered cargo');
} catch(e){console.error(context);throw e}
assert.equal(JSON.stringify([sites,cases]),original);
assert.equal(totals.scenarios,1632);
assert.equal(totals.days,97920);
console.log('Day 19 sweep, excludes reversed replays and separate intervention date controls',totals,stats);
assert(totals.contests>0&&totals.cargoArrivals>0&&totals.trips>0);
console.log('PASS host, household, cargo, fuel, exposure, displacement, recovery, input reversal and all 60 dates');
