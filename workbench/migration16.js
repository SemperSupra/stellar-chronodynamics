// Fictional end-of-day decision. Arrivals have already joined their destination.
// Stocks are after today's use. This function never debits them or moves anyone.
function migration16(s, b, capacity) {
  function decision(outbound, inbound, blocked, reason) {
    return {outbound, inbound, blocked, reason};
  }
  if (b.shortage > 0 || b.unserved > 0) {
    if (s.stress < 1) return decision(0, 0, 0, 'First day of shortfall');
    if (s.home <= 1) return decision(0, 0, 0, 'One resident must stay');
    if (s.away >= capacity) return decision(0, 0, 1, 'Receiving settlement full');
    if (b.awayShortage > 0 || b.awayUnserved > 0)
      return decision(0, 0, 1, 'Receiving settlement has unmet demand');
    if (!(b.awayWater >= 6 && b.awayEnergy >= 2))
      return decision(0, 0, 1, 'Receiving settlement lacks 6 L or 2 kWh in reserve');
    return decision(1, 0, 0, 'Repeated shortfall and a supported place available');
  }
  if (s.away === 0) return decision(0, 0, 0, 'Everyone is home');
  if (s.safe < 2) return decision(0, 0, 0, 'Waiting for three supplied days at home');
  if (!(b.water >= 6 && b.energy >= 2))
    return decision(0, 0, 0, 'Home lacks 6 L or 2 kWh in reserve');
  return decision(0, 1, 0, 'Home supplied for at least three days with reserves for one return');
}
