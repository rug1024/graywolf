// Explicit, browser-local channel assignments. KISS and SSIDs alone do not
// identify a network. Internet and unassigned ingress have explicit filters.
export const NETWORKS = [
  { id: 'aprs-vhf', key: 'netAprsVhf', label: 'APRS VHF' },
  { id: 'lora-aprs', key: 'netLoraAprs', label: 'LoRa APRS' },
  { id: 'meshcom', key: 'netMeshCom', label: 'MeshCom' },
];
export const STATION_FILTERS = [
  ...NETWORKS,
  { key: 'netLoraIgates', label: 'LoRa iGates', hint: 'Erkennbare LoRa-iGate-Stationen, unabhängig vom Empfangsweg. Mit anderen Häkchen kombinierbar.' },
];
export const OTHER_SOURCE_FILTERS = [
  { key: 'netAprsIs', label: 'APRS-IS' },
  { key: 'netUnassigned', label: 'Nicht zugeordnet' },
];
export const SOURCE_FILTERS = [...NETWORKS, ...OTHER_SOURCE_FILTERS];
export const RECEPTION_FILTERS = [...STATION_FILTERS, ...OTHER_SOURCE_FILTERS];
export const NETWORK_ASSIGNMENTS_KEY = 'gw_map_reception_networks';

export function parseNetworkAssignments(raw) {
  try {
    const value = typeof raw === 'string' ? JSON.parse(raw) : raw;
    const out = {};
    if (!value || typeof value !== 'object' || Array.isArray(value)) return out;
    for (const [channel, network] of Object.entries(value)) {
      if (/^(0|[1-9]\d*)$/.test(channel) && Number(channel) <= 4294967295
          && NETWORKS.some(n => n.id === network)) out[channel] = network;
    }
    return out;
  } catch { return {}; }
}

export function networkForReception(reception, assignments) {
  if (reception.via === 'is' || reception.direction === 'IS') return null;
  const id = Object.hasOwn(assignments, reception.channel) ? assignments[reception.channel] : null;
  return NETWORKS.find(n => n.id === id) || null;
}

// Old history has only the aggregate record. Partition its known fixes instead
// of assigning the entire trail to the most recently heard channel.
export function receptionViews(station) {
  if (station.receptions?.length) return station.receptions;
  const views = new Map();
  for (const pos of station.positions || []) {
    const id = `${pos.via || station.via}:${pos.direction || station.direction}:${pos.channel ?? station.channel}`;
    let view = views.get(id);
    if (!view) {
      view = { ...station, ...pos, positions: [], last_heard: pos.timestamp,
        last_direct_heard: null, receptions: undefined,
        channel: pos.channel ?? station.channel, direction: pos.direction || station.direction,
        via: pos.via || station.via, symbol_table: station.symbol_table, symbol_code: station.symbol_code,
        weather: (pos.channel ?? station.channel) === station.channel ? station.weather : undefined };
      views.set(id, view);
    }
    view.positions.push(pos);
    if (pos.direction === 'RX' && !pos.gated && !pos.hops &&
        (!view.last_direct_heard || Date.parse(pos.timestamp) > Date.parse(view.last_direct_heard))) {
      view.last_direct_heard = pos.timestamp;
    }
  }
  return [...views.values()];
}

function latestFirst(a, b) {
  const rank = p => p.direction === 'RX' ? (p.gated ? 0 : p.hops ? 2 : 3) : 1;
  return Date.parse(b.timestamp) - Date.parse(a.timestamp) || rank(b) - rank(a);
}

export function projectReceptionNetworks(stations, assignments, toggles, cutoffMs) {
  // Preserve the aggregate's RF-reachability reconciliation in the full
  // view. This affects presentation only; every ingress is filtered below.
  const allSources = SOURCE_FILTERS.every(source => toggles[source.key] !== false);
  const shown = new Map();
  const trails = new Map();
  for (const [call, station] of stations) {
    const views = receptionViews(station).filter(view => {
      if (Date.parse(view.last_heard) < cutoffMs || !view.positions?.length) return false;
      const network = networkForReception(view, assignments);
      const key = view.via === 'is' || view.direction === 'IS' ? 'netAprsIs'
        : network?.key || 'netUnassigned';
      const gateSelected = toggles.netLoraIgates !== false && !view.is_object && view.is_lora_igate === true;
      return toggles[key] !== false || gateSelected;
    });
    if (!views.length) continue;
    views.sort((a, b) => latestFirst(a.positions[0], b.positions[0]) || a.channel - b.channel);
    const positions = views.flatMap(v => v.positions).sort(latestFirst).slice(0, 500);
    const names = NETWORKS.filter(n => views.some(v => networkForReception(v, assignments)?.id === n.id)).map(n => n.label);
    const received = [...new Set(views.map(v => {
      const network = networkForReception(v, assignments);
      if (v.direction === 'IS' || v.via === 'is') return 'APRS-IS';
      return `${network?.label || 'Nicht zugeordnet'} · Ch ${v.channel}`;
    }))];
    const newest = views[0];
    const direct = views.map(v => v.last_direct_heard).filter(Boolean).sort((a, b) => Date.parse(b) - Date.parse(a))[0];
    const projected = { ...(allSources ? station : newest), callsign: station.callsign,
      source: station.source, is_object: station.is_object,
      positions: allSources ? station.positions : positions,
      last_direct_heard: allSources ? station.last_direct_heard : direct,
      weather: allSources ? station.weather : views.find(v => v.weather)?.weather,
      is_lora_igate: views.some(v => !v.is_object && v.is_lora_igate === true),
      network_names: names, reception_labels: received };
    shown.set(call, projected);
    // Independent histories prevent a line between different networks' fixes.
    for (const [index, view] of views.entries()) {
      trails.set(`${call}:${index}`, { ...view, callsign: station.callsign });
    }
  }
  return { stations: shown, trails };
}

export function stationIntersectsBounds(station, bbox, intersects) {
  return intersects(station.positions, bbox) ||
    (station.receptions || []).some(v => intersects(v.positions, bbox));
}
