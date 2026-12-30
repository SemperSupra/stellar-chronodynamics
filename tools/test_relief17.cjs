'use strict';
const assert=require('node:assert/strict'),fs=require('node:fs'),vm=require('node:vm'),path=require('node:path');
const src=['resources16','migration16','relief17'].map(n=>fs.readFileSync(path.join(__dirname,'../workbench',n+'.js'),'utf8')).join('\n');
const run=vm.runInNewContext(src+'\nrelief17');
const read=n=>JSON.parse(fs.readFileSync(path.join(process.argv[2]||'out',n+'.json'),'utf8'));
const sites=read('sites'),cases=read('cases');
const saved=JSON.stringify({sites,cases});
const q=Object.freeze({id:'Niv-3',peer:'Niv-2',route:0,shock:100,beds:1,day:13,extra:1});
const simulate=patch=>run(sites,cases,{...q,...patch});
const a=run(sites,cases,q),base=simulate({extra:0});
assert.deepEqual(a,simulate({id:q.peer,peer:q.id}));
assert.deepEqual(a.slice(0,3),base.slice(0,3));
assert.equal(a[2].priority,q.peer);
assert.equal(a[2].origins[q.peer].outbound,1);
assert.equal(a[2].origins[q.id].blocked,1);
assert.equal(a[3].priority,q.id);
assert.equal(a[3].origins[q.id].outbound,1);
assert.equal(a[3].origins[q.peer].blocked,1);
assert.equal(base[3].origins[q.id].outbound,0);
assert.equal(a[4].origins[q.id].away,1);
for(const patch of [{peer:q.id},{peer:'absent'},{id:'toString'},{id:null},{route:2},{beds:4},{beds:-1},
  {day:9},{day:70},{extra:2},{extra:true},{shock:'100'},{shock:101},{shock:2.5}])assert.throws(()=>simulate(patch));
let four=false,empty=false,both=false;
for(const beds of [0,1,2,3])for(const extra of [0,1])for(const day of [10,13,69]){
 const rows=simulate({beds,extra,day});
 assert.equal(rows.length,60);
 let priority=q.peer;
 for (const [i,r] of rows.entries()){
  assert.equal(r.day,10+i);
  assert.equal(r.beds,beds+(r.day>=day?extra:0));
  const o=Object.values(r.origins),n=o[0].outbound+o[1].outbound;
  assert.equal(r.priority,priority);
  if(n===1 && o.every(s=>s.requested)){
   assert.equal(r.origins[priority].outbound,1);
   priority=priority===q.id?q.peer:q.id;
  }
  assert.equal(r.reservedWater,6*n);assert.equal(r.reservedEnergy,2*n);
  assert(r.water>=r.reservedWater && r.energy>=r.reservedEnergy);
  if(r.shortage||r.unserved)assert.equal(n,0);
  assert(o[0].away+o[1].away+n<=r.beds);
  for(const s of o){
   assert.equal(s.home+s.away+s.inbound+s.outbound,4);
   assert.equal(s.requested,s.blocked+s.outbound);
  }
  four ||= o[0].away+o[1].away===4;
  both ||= n===2;
  empty ||= r.beds===0 && o.every(s=>s.blocked);
 }
}
assert(four && empty && both);
assert.equal(JSON.stringify({sites,cases}),saved);
console.log('PASS relief ledger, two successive contested awards, input reversal, 0 to 4 beds, validation and intervention boundaries');
