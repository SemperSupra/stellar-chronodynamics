// Two fictional origins share a single receiving station. Each new arrival
// consumes its first ration next morning, not when the seat is reserved.
function relief17(sites, cases, q) {
  const valid = (v, min, max) => Number.isInteger(v) && min <= v && v <= max;
  if (!q || ![q.id,q.peer].every(k => typeof k === 'string' && Object.hasOwn(sites,k)) ||
      q.id === q.peer || !valid(q.route,0,1) || !valid(q.shock,0,100) ||
      !valid(q.beds,0,3) || !valid(q.day,10,69) || !valid(q.extra,0,1))
    throw new RangeError('Invalid relief request');
  const scenario = cases[q.shock];
  if (scenario?.opening?.population !== 4 || scenario.days.length !== 5)
    throw new RangeError('Unsupported opening');
  const ids = [q.id,q.peer].sort();
  const states = Object.fromEntries(ids.map(k => [k,{
    home:4,away:0,energy:28,water:36,goods:0,stress:0,safe:0
  }]));
  let priority = ids[0], damage = 0, water = 36, energy = 28;
  const rows = [];
  for (let day=10; day<=69; day++) {
    damage = day<=14 ? scenario.days[day-10].society.state.damage : Math.max(0,damage-10);
    const beds = q.beds + (day >= q.day ? q.extra : 0);
    // Evaluate the station once, using the R016 guest side. Both home
    // projections below use only the independent R016 home side.
    const guests = states[ids[0]].away + states[ids[1]].away;
    const host = resources16({home:0,away:guests,energy:0,water:0,
      awayWater:water,awayEnergy:energy},1,4,0,day);
    water = host.awayWater;
    energy = host.awayEnergy;
    const origins = {};
    let occupied = guests;
    for (const id of ids) {
      const s = states[id], site = sites[id];
      const b = resources16({...s,away:0,awayWater:0,awayEnergy:0},
        site.flux,site.routes[q.route].haul,damage,day);
      // A zero-capacity probe distinguishes eligibility from admission and
      // identifies return travelers before allocating tomorrow's places.
      const m = migration16(s,b,0);
      occupied -= m.inbound;
      const deficit = b.shortage || b.unserved;
      origins[id] = {...m,requested:m.blocked,home:s.home,away:s.away-m.inbound,
        goods:s.goods+b.produced,produced:b.produced,energy:b.energy,water:b.water,
        solar:b.solar,load:b.load,haul:b.haul,spill:b.spill,
        shortage:b.shortage,unserved:b.unserved,
        stress:deficit?s.stress+1:0,safe:deficit?0:s.safe+1};
    }
    const order = priority===ids[0] ? ids : [ids[1],ids[0]];
    let admitted = 0;
    for (const id of order) {
      const r = origins[id];
      if (!r.requested) continue;
      const decision = migration16({...states[id],away:occupied+admitted},
        {...r,awayWater:water-6*admitted,awayEnergy:energy-2*admitted,
          awayShortage:host.awayShortage,awayUnserved:host.awayUnserved},beds);
      Object.assign(r,decision);
      r.home -= r.outbound;
      admitted += r.outbound;
    }
    rows.push({day,damage,beds,priority,water,energy,
      shortage:host.awayShortage,unserved:host.awayUnserved,solar:host.awaySolar,
      load:host.awayLoad,haul:host.awayHaul,spill:host.awaySpill,
      reservedWater:6*admitted,reservedEnergy:2*admitted,origins});
    // Only a contested award consumes the turn. No priority change on
    // days with zero supported places or when both requests succeed.
    if (admitted===1 && ids.every(id=>origins[id].requested)) priority = order[1];
    for (const id of ids) {
      const r = origins[id];
      states[id] = {...r,home:r.home+r.inbound,away:r.away+r.outbound};
    }
  }
  return rows;
}
