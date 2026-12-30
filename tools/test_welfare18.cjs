'use strict';
const assert=require('node:assert/strict'),fs=require('node:fs'),path=require('node:path'),vm=require('node:vm');
const welfare=vm.runInNewContext(fs.readFileSync(path.join(__dirname,'../workbench/welfare18.js'),'utf8')+'\nwelfare18');
function site(goods) {
  return {home:4,away:0,outbound:0,inbound:0,shortage:0,unserved:0,goods};
}
function ledger(){
  return Array.from({length:60},(_,i)=>({day:i+10,residents:2,guests:0,
    shortage:0,unserved:0,origins:{a:site(i),b:site(i*2)}}));
}
const rows=ledger();
assert.equal(welfare(rows).recovered,30);
assert.equal(welfare(rows).goods,177);
// Day 24. One leaves A after rationing. A's power and water deficits
// count once. B is fully supplied. Only two residents consume at the host.
Object.assign(rows[14].origins.a,{home:3,outbound:1,shortage:1,unserved:2});
rows[14].unserved=3;
// Day 25. One guest spends a night while B's evacuee departs.
Object.assign(rows[15],{guests:1,shortage:4,unserved:1});
Object.assign(rows[15].origins.a,{home:3,away:1});
Object.assign(rows[15].origins.b,{home:3,outbound:1,shortage:3});
// Day 26. Both start the trip home after eating at the host.
Object.assign(rows[16],{guests:2,shortage:1});
for(const o of Object.values(rows[16].origins)) Object.assign(o,{home:3,inbound:1});
const before=JSON.stringify(rows),s=welfare(rows);
assert.equal(JSON.stringify(rows),before);
assert.deepEqual(Array.from(s.byDay.slice(14,17),r=>r.deprived),[6,7,4]);
assert.equal(s.deprived,17);
assert.equal(s.hostExposure,9);
assert.equal(s.displaced,5);
assert.equal(s.waterGap,9);
assert.equal(s.powerGap,6);
assert.equal(s.recovered,33);
// A late relapse invalidates all earlier recovery claims.
rows[52].shortage=1;
assert.equal(welfare(rows).recovered,69);
rows[53].origins.b.unserved=1;
assert.equal(welfare(rows).recovered,null);
const late=ledger();
Object.assign(late[59].origins.b,{home:3,outbound:1});
assert.equal(welfare(late).recovered,null);
assert.throws(()=>welfare(rows.slice(1)));
for (const mutate of [r=>r.guests++,r=>r.day++,r=>r.residents--,
  r=>r.origins.a.home--,r=>r.origins.a.shortage=-1,r=>r.unserved=NaN]) {
  const x=ledger();mutate(x[5]);assert.throws(()=>welfare(x));
}
console.log('PASS exposure, simultaneous deficits, travel nights, sustained recovery, relapse and ledger refusals');
