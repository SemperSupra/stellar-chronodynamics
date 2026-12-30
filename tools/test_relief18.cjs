'use strict';
const fs=require('node:fs'),path=require('node:path'),vm=require('node:vm'),assert=require('node:assert/strict');
const run=vm.runInNewContext(['resources16','migration16','relief18'].map(n=>
 fs.readFileSync(path.join(__dirname,'../workbench',n+'.js'),'utf8')).join('\n')+'\nrelief18');
const read=f=>JSON.parse(fs.readFileSync(path.join(process.argv[2]||'out',f+'.json'),'utf8'));
const sites=read('sites'),cases=read('cases');
const q={id:'Niv-3',peer:'Niv-2',route:0,shock:100,beds:1,day:19,action:'water'};
const simulate=patch=>run(sites,cases,{...q,...patch});
const wet=simulate(),dry=simulate({action:'none'}),power=simulate({action:'power'});
assert.equal(dry[10].shortage,18);
assert.equal(wet[10].shortage,0);
assert.equal(wet[10].water,6);
assert.equal(wet[11].shortage,12);
assert.equal(dry[13].unserved,8);
assert.equal(power[13].unserved,0);
assert.equal(power[13].shortage,dry[13].shortage);
assert.equal(wet[9].sentWater,24);
assert.equal(wet[9].deliveredWater,0);
assert.equal(wet[10].deliveredWater,24);
assert.equal(wet[10].depotWater,0);
assert.equal(simulate({day:69,beds:0})[59].sentWater,24);
assert(simulate({day:10})[1].waterSpill>0);
assert(simulate({action:'power',day:16,beds:0})[7].energySpill>0);
const exhausted=simulate({beds:3,day:69});
assert.equal(exhausted[59].cargoRefused,1);
assert.equal(exhausted[59].depotWater,24);
assert(exhausted.some(r=>Object.values(r.origins).some(o=>o.blocked&&o.reason.includes('fuel'))));
assert(simulate({beds:3}).some(r=>Object.values(r.origins).some(o=>o.returnBlocked&&!o.inbound)));
for(const action of ['none','bed','power','water'])for(const beds of [0,1,2,3]){
 const rows=simulate({action,beds});
 assert.deepEqual(rows,simulate({action,beds,id:q.peer,peer:q.id}));
 for(const [i,r] of rows.entries()){
  const prev=rows[i-1],os=Object.values(r.origins);
  assert.equal(r.residents,2);
  assert.equal(r.guests,os.reduce((sum,o)=>sum+o.away+o.inbound,0));
  assert.equal(r.fuelUsed,os.reduce((sum,o)=>sum+o.outbound+o.inbound,0)+2*Number(r.sentWater+r.sentEnergy>0));
  assert.equal(r.fuel+r.fuelUsed,prev?.fuel??8);
  assert(r.fuel>=0);
  assert.equal(r.deliveredWater,prev?.sentWater??0);
  assert.equal(r.deliveredEnergy,prev?.sentEnergy??0);
  assert.equal(r.depotWater+r.sentWater,prev?.depotWater??24);
  assert.equal(r.depotEnergy+r.sentEnergy,prev?.depotEnergy??24);
  assert.equal(r.water+r.waterSpill+(r.residents+r.guests)*6-r.shortage,(prev?.water??36)+r.deliveredWater+(r.haul?24:0));
  assert.equal(r.energy+r.energySpill+r.load+r.haul+r.spill-r.unserved,(prev?.energy??28)+r.deliveredEnergy+r.solar);
 }
}
for(const action of [undefined,0,null,'fuel','extra'])assert.throws(()=>simulate({action}));
console.log('PASS host residents, delayed freight, overflow, exhausted fuel refusals, ledger bounds and reversal of inputs');
