const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');
const f = vm.runInNewContext(fs.readFileSync(__dirname + '/../workbench/resources16.js', 'utf8') + '\nresources16');
const initial = Object.freeze({home:2, away:2, water:24, energy:18, awayWater:24, awayEnergy:18});
const a = f(initial, 1, 4, 0, 17);
assert.equal(a.solar, 24);
assert.equal(a.haul, 4);
assert.equal(a.water, 36);
assert.equal(a.energy, 23);
assert.equal(a.produced, 1);
assert.equal(a.awayEnergy, 18);
assert.equal(a.awayWater, 36);
const depleted = {...initial, water:0, energy:0, awayWater:0, awayEnergy:0};
for (let day=18; day<=23; day++) {
  const x = f(depleted, 1, 4, 0, day);
  for (const k of ['energy','water','solar','haul','awayEnergy','awayWater','awaySolar','awayHaul','produced']) assert.equal(x[k],0);
  assert.equal(x.shortage, 12);
  assert.equal(x.awayShortage, 12);
  assert.equal(x.unserved, 12);
  assert.equal(x.awayUnserved, 10);
}
const restored = f(depleted, 1, 4, 0, 24);
assert.equal(restored.water, 12);
assert.equal(restored.awayWater, 12);
assert.equal(restored.awayEnergy, 0);
assert.equal(restored.produced, 1);
assert.equal(f(initial, 1.0625, 4, 0, 10).solar, 26);
assert.equal(f(initial, 2, 4, 100, 10).solar, 0);
assert.equal(f({...initial, energy:64, water:36}, 2, 4, 0, 69).spill, 27);
for (const x of [[0,4,0,10],[1,0,0,10],[1,4,101,10],[1,4,0,70]]) assert.throws(()=>f(initial,...x));
assert.throws(()=>f({...initial,awayWater:37},1,4,0,10));
let s = initial;
let days = 0;
for (let day=10;day<=69;day++){
  const b = f(s,1,4,0,day);
  assert.equal(s.energy+b.solar, b.energy+b.load-b.unserved+b.haul+3*b.produced+b.spill);
  assert.equal(s.awayEnergy+b.awaySolar, b.awayEnergy+b.awayLoad-b.awayUnserved+b.awayHaul+b.awaySpill);
  assert.equal(s.water+(b.haul?24:0),b.water+12-b.shortage);
  assert.equal(s.awayWater+(b.awayHaul?24:0),b.awayWater+12-b.awayShortage);
  if (b.awayShortage) days++;
  s = {...s,...b};
}
assert(days>=3 && s.awayShortage===0 && s.awayEnergy>0);
console.log('PASS R016 resources, 60-day ledgers, finite receiving station, outage, restart and refusals');
