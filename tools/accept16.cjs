'use strict';
// Independent accounting and policy oracle. Only the season entry point is called.
const assert = require('node:assert/strict');
const fs = require('node:fs'), path = require('node:path'), vm = require('node:vm');
const input = process.argv[2] || 'out';
const read = file => fs.readFileSync(file, 'utf8');
const src = ['resources16','migration16','season16'].map(name =>
  read(path.join(__dirname, '../workbench', name+'.js'))).join('\n');
const season = vm.runInNewContext(src+'\nseason16', {});
const sites = JSON.parse(read(path.join(input,'sites.json')));
const cases = JSON.parse(read(path.join(input,'cases.json')));
const original = JSON.stringify([sites,cases]);
assert.equal(Object.keys(sites).length,34);
assert.equal(Object.keys(cases).length,101);
const stats = {days:0, hostsFull:0, hostWaterDeficitDays:0, returns:0,
  stockRecovered:0, hostRecovered:0, resumedProduction:0};
let context;
function balance(people, water, energy, cost, solar, load, down, workshop,
                 actualWater, actualEnergy, haul, shortage, unserved, spill, produced) {
  // Conservation across a site. Trips sell no partial loads. Deficits are unmet use.
  const available = energy + solar;
  const need = 6 * people;
  assert.equal(unserved, Math.max(load-available,0));
  const trip = !down && available-load>=cost && water-need<=12;
  assert.equal(haul,trip ? cost : 0);
  assert.equal(shortage,Math.max(need-water-(trip ? 24 : 0),0));
  assert.equal(water + (trip ? 24 : 0) + shortage, actualWater + need);
  assert(actualWater>=0 && actualWater<=36);
  const surplus = available + unserved - load - haul;
  const units = workshop && !shortage && !unserved ?
    Math.min(Math.floor(people/2),Math.floor(surplus/3)) : 0;
  assert.equal(produced,units);
  assert.equal(surplus,actualEnergy + 3*units + spill);
  assert(actualEnergy>=0 && actualEnergy<=64 && spill>=0 && (!spill || actualEnergy===64));
}
function verify(id,idx,n,capacity=2) {
  const site=sites[id], trial=cases[n];
  const rows=capacity===2 ? season(site,idx,trial) : season(site,idx,trial,capacity);
  assert.equal(rows.length,60);
  let p={home:4,away:0,outbound:0,inbound:0,energy:28,water:36,
    awayEnergy:28,awayWater:36,goods:0,stress:0,safe:0};
  for(let i=0;i<60;i++) {
    const d=i+10, r=rows[i], down=d>=18 && d<=23;
    context={id,idx,n,capacity,day:d};
    assert.equal(r.day,d);
    assert.equal(r.damage,i<5 ? trial.days[i].society.state.damage : Math.max(0,p.damage-10));
    const h=p.home+p.inbound, a=p.away+p.outbound;
    assert.equal(r.solar,down ? 0 : Math.round(Math.min(48,24*site.flux)*(1-r.damage/100)));
    assert.equal(r.load,8+Math.ceil(6*Math.abs(Math.log2(site.flux)))+2*h);
    assert.equal(r.awaySolar,down ? 0 : 14);
    assert.equal(r.awayLoad,6+2*a);
    balance(h,p.water,p.energy,site.routes[idx].haul,r.solar,r.load,down,true,
      r.water,r.energy,r.haul,r.shortage,r.unserved,r.spill,r.produced);
    balance(a,p.awayWater,p.awayEnergy,4,r.awaySolar,r.awayLoad,down,false,
      r.awayWater,r.awayEnergy,r.awayHaul,r.awayShortage,r.awayUnserved,r.awaySpill,0);
    assert.equal(r.goods,p.goods+r.produced);
    const deficit=r.shortage+r.unserved>0;
    assert.equal(r.stress,deficit ? p.stress+1 : 0);
    assert.equal(r.safe,deficit ? 0 : p.safe+1);
    const request=r.stress>=2 && h>1;
    const support=a<capacity && !r.awayShortage && !r.awayUnserved && r.awayWater>=6 && r.awayEnergy>=2;
    assert.equal(r.blocked,Number(request && !support));
    assert.equal(r.outbound,Number(request && support));
    assert.equal(r.inbound,Number(a>0 && r.safe>=3 && r.water>=6 && r.energy>=2));
    assert.equal(r.home,h-r.outbound);
    assert.equal(r.away,a-r.inbound);
    assert.equal(r.home+r.away+r.outbound+r.inbound,4);
    assert(r.home>0 && r.away>=0 && r.away+r.outbound<=capacity);
    assert(typeof r.reason==='string' && r.reason.trim().length>0);
    if(capacity===2) {
      stats.days++;
      if(r.blocked && a===capacity) stats.hostsFull++;
      if(r.awayShortage) stats.hostWaterDeficitDays++;
      stats.returns+=r.inbound;
    }
    p=r;
  }
  if(capacity===2){
    const outage=rows.slice(8,14), later=rows.slice(14);
    if(outage.some(r=>r.water===0) && later.some(r=>r.water>0 && !r.shortage)) stats.stockRecovered++;
    if(outage.some(r=>r.awayWater===0 && r.away>0) && later.some(r=>r.awayWater>0 && !r.awayShortage)) stats.hostRecovered++;
    if(outage.some(r=>!r.produced) && later.some(r=>r.produced)) stats.resumedProduction++;
  }
  return rows;
}
let changed=0, production=0;
try {
  for(const id of Object.keys(sites)) for(const idx of [0,1]) {
    const runs=Array.from({length:101},(_,n)=>verify(id,idx,n));
    const restricted=verify(id,idx,100,1);
    if(runs[100].some((r,i)=>r.home!==restricted[i].home)) changed++;
    if(runs[100][59].goods!==restricted[59].goods) production++;
    assert.deepEqual(runs[60],season(sites[id],idx,cases[60],2));
  }
} catch(err) { console.error('First failing context',context); throw err; }
// The default sweep fills both beds before the station runs dry.
// With a third bed we can isolate a refusal driven by water alone.
const dry=verify('Niv-2',0,60,3)[9];
assert.deepEqual([dry.day,dry.away,dry.awayWater,dry.awayShortage,dry.blocked,dry.outbound],
  [19,2,0,6,1,0]);
assert(dry.awayEnergy>=2 && dry.awayUnserved===0);
assert(verify('Niv-3',0,100,0).every(r=>r.home===4 && !r.away && !r.outbound && !r.inbound));
assert.equal(JSON.stringify([sites,cases]),original);
assert.equal(stats.days,412080);
console.log('Two-bed branch',stats,'One vs two beds at shock 100, 68 pairs',
  {homeTrajectoryChanged:changed,finalGoodsChanged:production});
for(const [key,value] of Object.entries(stats)) assert(value>0,key);
assert(changed>0);
console.log('PASS balances, finite host admissions, overnight transit, returns, recovery and replay');
