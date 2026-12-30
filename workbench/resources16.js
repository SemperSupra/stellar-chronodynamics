// Fictional daily ledgers after arrivals, before departures. Transit provisions
// are outside these budgets. The receiving station has its own array and well.
// A common disruption shuts both arrays and water routes for days 18 through 23.
// Neither a deficit nor a spill carries forward as stock. No borrowed supply.
function resources16(s, flux, cost, damage, day) {
  const valid = (x, hi) => Number.isInteger(x) && x >= 0 && x <= hi;
  if (!Number.isFinite(flux) || flux <= 0 || !Number.isSafeInteger(cost) || cost <= 0 ||
      !valid(day, 69) || day < 10 || !valid(damage, 100) ||
      !valid(s.home, 4) || !valid(s.away, 4) || s.home + s.away > 4 ||
      !valid(s.water, 36) || !valid(s.awayWater, 36) ||
      !valid(s.energy, 64) || !valid(s.awayEnergy, 64)) {
    throw new RangeError('Outside the R016 daily resource scenario');
  }
  const online = day < 18 || day > 23;
  // R015 home parameters with JavaScript nearest-integer rounding (ties up).
  const solar = online ? Math.round(Math.min(48, 24 * flux) * (1 - damage / 100)) : 0;
  const load = 8 + Math.ceil(6 * Math.abs(Math.log2(flux))) + 2 * s.home;
  const awaySolar = online ? 14 : 0;
  const awayLoad = 6 + 2 * s.away;

  function balance(people, water, energy, supply, demand, tripCost, workshop) {
    const net = energy + supply - demand;
    const unserved = Math.max(0, -net);
    energy = Math.max(0, net);
    // One 24 L trip at most, if the full delivery fits after daily consumption.
    const liters = 6 * people;
    const haul = online && energy >= tripCost && water + 24 - liters <= 36 ? tripCost : 0;
    energy -= haul;
    water += (haul ? 24 : 0) - liters;
    const shortage = Math.max(0, -water);
    water = Math.max(0, water);
    const produced = workshop && !shortage && !unserved
      ? Math.min(Math.floor(people / 2), Math.floor(energy / 3)) : 0;
    energy -= 3 * produced;
    const spill = Math.max(0, energy - 64);
    return {water, energy: energy - spill, shortage, unserved, haul, produced, spill};
  }

  const home = balance(s.home, s.water, s.energy, solar, load, cost, true);
  const host = balance(s.away, s.awayWater, s.awayEnergy, awaySolar, awayLoad, 4, false);
  return {...home, solar, load, awaySolar, awayLoad, awayWater: host.water,
    awayEnergy: host.energy, awayShortage: host.shortage, awayUnserved: host.unserved,
    awayHaul: host.haul, awaySpill: host.spill};
}
