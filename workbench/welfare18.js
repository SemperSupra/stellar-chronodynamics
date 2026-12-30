// Exposure measures person-days at a site with unmet demand. It does not
// estimate individual rations, injuries or deaths. Displacement counts nights.
function welfare18(days) {
  if (!Array.isArray(days) || days.length !== 60) throw new RangeError('Expected days 10–69');
  const totals = {deprived:0, displaced:0, recovered:null, goods:0,
    waterGap:0, powerGap:0, hostExposure:0, byDay:[]};
  const count = v => Number.isSafeInteger(v) && v >= 0;
  let streak = 0;
  for (let i=0; i<60; i++) {
    const row = days[i], origins = Object.values(row.origins);
    if (row.day !== 10+i || origins.length !== 2 || row.residents !== 2 ||
        ![row,...origins].every(s => count(s.shortage) && count(s.unserved)))
      throw new RangeError('Invalid day, host or unmet demand');
    let guests=0, exposed=0, displaced=0, goods=0;
    let waterGap=row.shortage, powerGap=row.unserved;
    for (const o of origins) {
      if (![o.home,o.outbound,o.away,o.inbound,o.goods].every(count) ||
          o.home + o.outbound + o.away + o.inbound !== 4)
        throw new RangeError('Invalid origin ledger');
      // Rations precede departures. Return travelers consumed at the host.
      if (o.shortage || o.unserved) exposed += o.home + o.outbound;
      guests += o.away + o.inbound;
      displaced += o.away + o.inbound + o.outbound;
      goods += o.goods;
      waterGap += o.shortage;
      powerGap += o.unserved;
    }
    if (guests !== row.guests) throw new RangeError('Unbalanced guest ledger');
    const hostExposure = row.shortage || row.unserved ? row.residents + guests : 0;
    const deprived = exposed + hostExposure;
    totals.byDay.push({day:row.day,deprived,displaced,hostExposure,waterGap,powerGap,goods});
    totals.deprived += deprived;
    totals.displaced += displaced;
    totals.hostExposure += hostExposure;
    totals.waterGap += waterGap;
    totals.powerGap += powerGap;
    totals.goods = goods;
    // The six-day outage ends after day 23. A relapse voids the prior recovery.
    streak = row.day >= 24 && !(waterGap || powerGap || displaced) ? streak + 1 : 0;
    if (streak === 0) totals.recovered = null;
    if (streak === 7) totals.recovered = row.day;
  }
  return totals;
}
