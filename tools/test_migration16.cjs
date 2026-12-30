'use strict';
const fs = require('node:fs'), vm = require('node:vm'), assert = require('node:assert/strict');
const script = fs.readFileSync(require.resolve('../workbench/migration16.js'), 'utf8');
const decide = vm.runInNewContext(script + '\nmigration16', {});
let checks = 0;
function check(s, b, cap, expected) {
  const opening = Object.freeze({home: 3, away: 1, stress: 1, safe: 0, ...s});
  const balance = Object.freeze({shortage: 0, unserved: 0, awayShortage: 0, awayUnserved: 0,
    water: 6, energy: 2, awayWater: 6, awayEnergy: 2, ...b});
  const d = decide(opening, balance, cap);
  assert.deepEqual([d.outbound, d.inbound, d.blocked], expected);
  assert.ok(typeof d.reason === 'string' && d.reason.trim());
  assert.deepEqual(d, decide(opening, balance, cap));
  checks++;
}
const wait = [0,0,0], leave = [1,0,0], back = [0,1,0], denied = [0,0,1];
const recovery = {stress: 0, safe: 2};
for (const deficit of [{shortage: 1}, {unserved: 1}, {shortage: 1, unserved: 1}]) {
  check({stress: 0}, deficit, 2, wait);
  check({}, deficit, 2, leave);
  check({home: 1}, deficit, 2, wait);
  check({}, deficit, 1, denied);
  check({away: 0}, deficit, 0, denied);
  check(recovery, deficit, 2, wait);
  for (const limit of [{awayWater: 5}, {awayEnergy: 1}, {awayShortage: 1}, {awayUnserved: 1}])
    check({}, {...deficit, ...limit}, 2, denied);
}
check({}, {}, 2, wait);
check({stress: 0, safe: 1}, {}, 2, wait);
check(recovery, {}, 1, back);
check(recovery, {awayShortage: 1}, 1, back);
check(recovery, {water: 5}, 2, wait);
check(recovery, {energy: 1}, 2, wait);
check({...recovery, away: 0}, {}, 2, wait);
check({...recovery, safe: 6}, {}, 2, back);
console.log('PASS', checks, 'deterministic migration decisions including refusal and return');
