// Two fictional origins share a single receiving station. Each new arrival
// consumes its first ration next morning, not when the seat is reserved.
function relief18(sites, cases, q) {
  const valid = (v, min, max) => Number.isInteger(v) && min <= v && v <= max;
  if (!q || ![q.id,q.peer].every(k => typeof k === 'string' && Object.hasOwn(sites,k)) ||
      q.id === q.peer || !valid(q.route,0,1) || !valid(q.shock,0,100) ||
      !valid(q.beds,0,3) || !valid(q.day,10,69) || !['none','bed','water','power'].includes(q.action))
    throw new RangeError('Invalid relief request');
  const scenario = cases[q.shock];
  if (scenario?.opening?.population !== 4 || scenario.days.length !== 5)
    throw new RangeError('Unsupported opening');
  const ids = [q.id,q.peer].sort();
  const states = Object.fromEntries(ids.map(k => [k,{
    home:4,away:0,energy:28,water:36,goods:0,stress:0,safe:0
  }]));
  let priority = ids[0], damage = 0, water = 36, energy = 28;
  // One independent stock of fuel for relief freight and all passenger legs.
  // Local water collection uses station electricity, not transport fuel.
  let fuel=8, depotWater=24, depotEnergy=24, sentWater=0, sentEnergy=0;
  const rows = [];
  for (let day=10; day<=69; day++) {
    damage = day<=14 ? scenario.days[day-10].society.state.damage : Math.max(0,damage-10);
    const beds = q.beds + Number(day >= q.day && q.action==='bed');
    const openingFuel=fuel;
    const deliveredWater=sentWater, deliveredEnergy=sentEnergy;
    sentWater=sentEnergy=0;
    // Unload yesterday's freight before consumption. Tank overflow is lost.
    const waterSpill=Math.max(0,water+deliveredWater-36);
    const energySpill=Math.max(0,energy+deliveredEnergy-64);
    water+=deliveredWater-waterSpill;
    energy+=deliveredEnergy-energySpill;
    const residents=2, guests=states[ids[0]].away+states[ids[1]].away;
    const people=residents+guests, online=day<18||day>23;
    const solar=online?20:0, load=6+2*people;
    const unserved=Math.max(0,load-energy-solar);
    energy+=solar+unserved-load;
    const haul=online&&energy>=4&&water+24-6*people<=36 ? 4 : 0;
    energy-=haul;
    const spill=Math.max(0,energy-64);
    energy-=spill;
    water+=(haul?24:0)-6*people;
    const shortage=Math.max(0,-water);
    water+=shortage;

    // One finite shipment may depart even during the local outage. It is
    // never available on dispatch day. Day 69 freight can remain in transit.
    let cargoRefused=0;
    if(day===q.day && (q.action==='water'||q.action==='power')){
      if(fuel<2) cargoRefused=1;
      else {
        fuel-=2;
        if(q.action==='water'){sentWater=depotWater;depotWater=0}
        else {sentEnergy=depotEnergy;depotEnergy=0}
      }
    }
    const origins = {};
    let occupied = guests;
    for (const id of ids) {
      const s = states[id], site = sites[id];
      const b = resources16({...s,away:0,awayWater:0,awayEnergy:0},
        site.flux,site.routes[q.route].haul,damage,day);
      // A zero-capacity probe distinguishes eligibility from admission and
      // identifies return travelers before allocating tomorrow's places.
      const m = migration16(s,b,0);
      // Returns precede outbound requests. Simultaneous returns use sorted ID.
      const returnBlocked=Number(m.inbound && !fuel);
      if(returnBlocked){
        m.inbound=0;
        m.reason='Return delayed by exhausted transport fuel';
      }
      fuel-=m.inbound;
      occupied -= m.inbound;
      const deficit = b.shortage || b.unserved;
      origins[id] = {...m,returnBlocked,requested:m.blocked,home:s.home,away:s.away-m.inbound,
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
          awayShortage:shortage,awayUnserved:unserved},beds);
      if(decision.outbound && !fuel){
        decision.outbound=0;
        decision.blocked=1;
        decision.reason='Transport fuel exhausted';
      }
      fuel-=decision.outbound;
      Object.assign(r,decision);
      r.home -= r.outbound;
      admitted += r.outbound;
    }
    rows.push({day,damage,beds,priority,water,energy,
      residents,guests,shortage,unserved,solar,load,haul,spill,
      fuel,fuelUsed:openingFuel-fuel,cargoRefused,depotWater,depotEnergy,
      sentWater,sentEnergy,deliveredWater,deliveredEnergy,waterSpill,energySpill,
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
