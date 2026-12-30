'use strict';
// Black-box oracle. The only model function called here is relief17.
// Sample adjacent registers in sorted order, including the last-to-first pair.
const assert=require('node:assert/strict');
const fs=require('node:fs'),vm=require('node:vm'),path=require('node:path');
const read=f=>fs.readFileSync(f,'utf8');
const input=f=>JSON.parse(read(path.join(process.argv[2]||'out',f+'.json')));
const source=['resources16','migration16','relief17'].map(f=>read(path.join(__dirname,'../workbench',f+'.js'))).join('\n');
const relief=vm.runInNewContext(source+'\nrelief17',{});
const sites=input('sites'),cases=input('cases'),ids=Object.keys(sites).sort();
assert.equal(ids.length,34);
const original=JSON.stringify([sites,cases]);
const totals={pairs:0,days:0,simultaneous:0,contested:0,repeatContests:0,
  supplyRefusals:0,returns:0,changedTravel:0,changedCombinedProduction:0};
let context;

// Balance identities use stocks before arrivals and consumption after arrivals.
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
function verify(q,stats) {
  const keys=[q.id,q.peer].sort();
  const rows=relief(sites,cases,Object.freeze(q));
  assert.equal(rows.length,60);
  assert.deepEqual(rows,relief(sites,cases,{...q,id:q.peer,peer:q.id}));
  const init={home:4,away:0,outbound:0,inbound:0,energy:28,water:36,goods:0,stress:0,safe:0};
  let prior={...init,origins:{[q.id]:init,[q.peer]:init}};
  let turn=0;
  for(let i=0;i<60;i++){
    const day=i+10,r=rows[i],online=day<18||day>23;
    context={q,day};
    assert.equal(r.day,day);
    assert.deepEqual(Object.keys(r.origins).sort(),keys);
    assert.equal(r.beds,q.beds+(day>=q.day?q.extra:0));
    const damage=day<15?cases[q.shock].days[i].society.state.damage:Math.max(0,prior.damage-10);
    assert.equal(r.damage,damage);
    let morning=0,departures=0;
    const pending=[];
    for(const id of keys){
      const o=r.origins[id],p=prior.origins[id],site=sites[id];
      const residents=p.home+p.inbound,guests=p.away+p.outbound;
      morning+=guests;
      const solar=online?Math.round(Math.min(48,24*site.flux)*(1-damage/100)):0;
      const load=8+Math.ceil(6*Math.abs(Math.log2(site.flux)))+2*residents;
      ledger(p,o,residents,online,solar,load,site.routes[q.route].haul,true);
      const bad=o.shortage+o.unserved>0;
      assert.equal(o.stress,bad?p.stress+1:0);
      assert.equal(o.safe,bad?0:p.safe+1);
      assert.equal(o.requested,Number(o.stress>=2&&residents>1));
      if(o.requested) pending.push(id);
      assert.equal(o.inbound,Number(guests>0&&o.safe>=3&&o.water>=6&&o.energy>=2));
      departures+=o.inbound;
      assert.equal(o.away,guests-o.inbound);
      assert.equal(o.home,residents-o.outbound);
      assert.equal(o.home+o.away+o.inbound+o.outbound,4);
      assert(o.home>=1&&o.away>=0);
      assert(typeof o.reason==='string'&&o.reason.trim());
    }
    ledger(prior,r,morning,online,online?14:0,6+2*morning,4,false);
    const free=r.beds-morning+departures;
    const supported=r.unserved||r.shortage?0:Math.min(free,Math.floor(r.energy/2),Math.floor(r.water/6));
    const admitted=Math.min(pending.length,supported);
    assert.equal(r.priority,keys[turn%2]);
    assert(admitted>=0&&admitted<=free);
    assert.equal(r.reservedWater,6*admitted);
    assert.equal(r.reservedEnergy,2*admitted);
    if(stats){
      stats.days++;
      stats.simultaneous+=Number(pending.length===2);
      stats.returns+=departures;
      stats.supplyRefusals+=Math.min(free,pending.length)-admitted;
    }
    if(pending.length===2&&admitted===1){
      if(stats){stats.contested++;stats.repeatContests+=Number(turn>0)}
      if(turn%2) pending.reverse();
      turn++;
    }
    for(const id of keys){
      const o=r.origins[id];
      assert.equal(o.outbound,Number(pending.slice(0,admitted).includes(id)));
      assert.equal(o.blocked,o.requested-o.outbound);
    }
    prior=r;
  }
  return rows;
}
function compare(q,stats){
  const a=verify({...q,extra:0},stats),b=verify({...q,extra:1},stats);
  assert.deepEqual(a.slice(0,q.day-10),b.slice(0,q.day-10));
  if(stats){
    stats.pairs++;
    stats.changedTravel+=Number(a.some((row,i)=>[q.id,q.peer].some(id=>
       row.origins[id].outbound!==b[i].origins[id].outbound || row.origins[id].inbound!==b[i].origins[id].inbound)));
    const goods=rows=>rows[59].origins[q.id].goods+rows[59].origins[q.peer].goods;
    stats.changedCombinedProduction+=Number(goods(a)!==goods(b));
  }
}
try {
  for(const [i,id] of ids.entries()) for(const route of [0,1]) for(const shock of [0,60,100])
    for(const beds of [0,1,2,3]) compare({id,peer:ids[(i+1)%ids.length],route,shock,beds,day:19},totals);
  for(let day=10;day<=69;day++)compare({id:'Niv-3',peer:'Niv-2',route:0,shock:100,beds:1,day});
} catch(e) {console.error(context);throw e}
assert.equal(JSON.stringify([sites,cases]),original);
console.log('Day 19 control vs extra bed. Counts exclude reversed replays and separate day sweep.',totals);
assert.equal(totals.pairs,816);
assert.equal(totals.days,97920);
for(const [k,v] of Object.entries(totals)) assert(v>0,k);
console.log('PASS both origins, shared stocks, admission, priority, order, all 60 effective days and unchanged prefixes');
