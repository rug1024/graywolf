import test from 'node:test';
import assert from 'node:assert/strict';
import { NETWORKS, SOURCE_FILTERS, RECEPTION_FILTERS, parseNetworkAssignments, projectReceptionNetworks, stationIntersectsBounds } from './reception-networks.js';
import { parseLayerToggles } from './layer-toggles-core.js';
import { directHeardWithin } from './direct-rx-core.js';
import { isRfOnly } from './rf-only-core.js';

const at = seconds => new Date(Date.UTC(2026, 11, 23, 12, 0, seconds)).toISOString();
const point = (channel, seconds, lat = channel, extra = {}) =>
  ({ channel, lat, lon: 7, timestamp: at(seconds), direction: 'RX', via: 'rf', hops: 0, ...extra });
const view = (channel, seconds, extra = {}) => ({ callsign: 'TEST-1', channel,
  direction: 'RX', via: 'rf', last_heard: at(seconds), last_direct_heard: at(seconds),
  positions: [point(channel, seconds), point(channel, seconds - 2)], ...extra });
const assignments = { 1: 'aprs-vhf', 2: 'lora-aprs', 3: 'meshcom' };
const station = { ...view(3, 10), receptions: [view(1, 2), view(2, 4), view(3, 10)] };
const input = s => new Map([[s.callsign, s]]);
const show = (flags, s = station, mapping = assignments) =>
  projectReceptionNetworks(input(s), mapping, flags, Date.parse(at(-60)));

test('all eight checkbox combinations choose only the matching position histories', () => {
  for (let mask = 0; mask < 8; mask++) {
    const flags = Object.fromEntries(NETWORKS.map((n, i) => [n.key, !!(mask & (1 << i))]));
    const result = show(flags);
    if (!mask) { assert.equal(result.stations.size, 0); assert.equal(result.trails.size, 0); continue; }
    const selected = [1, 2, 3].filter((_, i) => mask & (1 << i));
    const node = result.stations.get('TEST-1');
    assert.equal(node.positions[0].channel, Math.max(...selected));
    assert.deepEqual([...result.trails.values()].map(v => v.channel).sort(), selected);
    for (const trail of result.trails.values()) {
      assert.ok(trail.positions.every(p => p.channel === trail.channel), 'no line between different networks');
    }
  }
});

test('new defaults and old saved layer preferences enable all reception networks', () => {
  for (const saved of [null, '{}', '{"trails":false}']) {
    const flags = parseLayerToggles(saved);
    assert.ok(NETWORKS.every(n => flags[n.key]));
    assert.equal(show(flags).stations.size, 1);
  }
});

test('MC badge membership survives a later VHF reception of the same callsign', () => {
  const s = { ...view(1, 20), receptions: [view(3, 10), view(1, 20)] };
  assert.deepEqual(show({}, s).stations.get('TEST-1').network_names, ['APRS VHF', 'MeshCom']);
  assert.deepEqual(show({ netMeshCom: false }, s).stations.get('TEST-1').network_names, ['APRS VHF']);
  assert.equal(show({ netAprsVhf: false, netLoraAprs: false }, s).stations.get('TEST-1').positions[0].channel, 3);
});

test('Internet and unknown channels use independent visible filters without false radio labels', () => {
  const s = { ...view(1, 20, { via: 'is', direction: 'IS' }), receptions: undefined };
  s.positions = [point(1, 20, 1, { via: 'is', direction: 'IS' })];
  assert.equal(show({}, s).stations.size, 1);
  assert.deepEqual(show({}, s).stations.get('TEST-1').network_names, []);
  assert.equal(show({ netLoraAprs: false }, s).stations.size, 1);
  assert.equal(show({ netAprsIs: false }, s).stations.size, 0);
  assert.equal(show({ netLoraAprs: false }, station, {}).stations.size, 1);
  assert.equal(show({ netUnassigned: false }, station, {}).stations.size, 0);
  assert.deepEqual(show({}, s).stations.get('TEST-1').reception_labels, ['APRS-IS']);
});

test('all 32 combinations equal the union of explicitly selected sources', () => {
  const internet = { ...view(0, 20, { via: 'is', direction: 'IS' }), callsign: 'INET', receptions: undefined,
    positions: [point(0, 20, 1, { via: 'is', direction: 'IS' })] };
  const unknown = { ...view(99, 20), callsign: 'UNKNOWN' };
  const stations = new Map([['TEST-1', station], ['INET', internet], ['UNKNOWN', unknown]]);
  for (let mask = 0; mask < 32; mask++) {
    const flags = Object.fromEntries(SOURCE_FILTERS.map((n, i) => [n.key, !!(mask & (1 << i))]));
    const result = projectReceptionNetworks(stations, assignments, flags, Date.parse(at(-60)));
    const expected = [];
    if (mask & 7) expected.push('TEST-1');
    if (mask & 8) expected.push('INET');
    if (mask & 16) expected.push('UNKNOWN');
    assert.deepEqual([...result.stations.keys()].sort(), expected.sort(), `selection ${mask}`);
    if (!mask) assert.equal(result.trails.size, 0);
    if (mask & 7) {
      const selected = [1, 2, 3].filter((_, i) => mask & (1 << i));
      assert.equal(result.stations.get('TEST-1').positions[0].channel, Math.max(...selected));
    }
  }
});

test('checking the last radio network never silently reveals Internet or unassigned stations', () => {
  const flags = { netAprsVhf: true, netLoraAprs: true, netMeshCom: true, netAprsIs: false, netUnassigned: false };
  const unknown = { ...view(99, 20), callsign: 'UNKNOWN' };
  const internet = { ...view(0, 20), callsign: 'INET', via: 'is', direction: 'IS' };
  const stations = new Map([['TEST-1', station], ['UNKNOWN', unknown], ['INET', internet]]);
  const filtered = values => projectReceptionNetworks(stations, assignments, values, Date.parse(at(-60)));
  const union = new Set();
  for (const network of NETWORKS) {
    const only = { ...flags, netAprsVhf: false, netLoraAprs: false, netMeshCom: false, [network.key]: true };
    for (const call of filtered(only).stations.keys()) union.add(call);
  }
  assert.deepEqual([...filtered(flags).stations.keys()], [...union]);
  assert.deepEqual([...union], ['TEST-1']);
});

test('all radio networks selected cannot reuse an excluded Internet position or weather', () => {
  const radio = view(1, 10, { weather: { temp_f: 40 } });
  const internet = view(0, 20, { via: 'is', direction: 'IS', weather: { temp_f: 100 } });
  internet.positions = [point(0, 20, 90, { via: 'is', direction: 'IS' })];
  const s = { ...internet, receptions: [radio, internet] };
  const node = show({ netAprsIs: false, netUnassigned: false }, s).stations.get('TEST-1');
  assert.equal(node.positions[0].channel, 1);
  assert.equal(node.positions[0].lat, 1);
  assert.equal(node.channel, 1);
  assert.deepEqual(node.weather, radio.weather);
  assert.deepEqual(node.reception_labels, ['APRS VHF · Ch 1']);
});

test('the full view preserves aggregate RF reachability for a static fix heard again on IS', () => {
  const radio = view(1, 10);
  const internet = view(0, 20, { via: 'is', direction: 'IS' });
  internet.positions = [point(0, 20, 1, { via: 'is', direction: 'IS' })];
  const s = { ...internet, positions: [point(1, 20)], last_direct_heard: at(10), receptions: [radio, internet] };
  const full = show({}, s).stations.get('TEST-1');
  assert.ok(isRfOnly(full));
  assert.equal(full.last_direct_heard, at(10));
  const internetOnly = show({ netAprsVhf: false, netLoraAprs: false, netMeshCom: false, netUnassigned: false }, s).stations.get('TEST-1');
  assert.equal(isRfOnly(internetOnly), false);
});

test('weather, RF Only and Direct RX follow the selected channel', () => {
  const mesh = view(3, 10, { weather: { temp_f: 40 } });
  const vhf = view(1, 20, { weather: undefined, last_direct_heard: null });
  vhf.positions = [point(1, 20, 1, { gated: true })];
  const s = { ...vhf, weather: mesh.weather, receptions: [mesh, vhf] };
  const onlyMesh = show({ netAprsVhf: false, netLoraAprs: false }, s).stations.get('TEST-1');
  assert.deepEqual(onlyMesh.weather, mesh.weather);
  assert.ok(isRfOnly(onlyMesh));
  assert.ok(directHeardWithin(onlyMesh, Date.parse(at(0))));
  const onlyVhf = show({ netLoraAprs: false, netMeshCom: false }, s).stations.get('TEST-1');
  assert.equal(onlyVhf.weather, undefined);
  assert.equal(isRfOnly(onlyVhf), false);
  assert.equal(directHeardWithin(onlyVhf, Date.parse(at(0))), false);
});

test('expired reception membership does not keep a MeshCom badge alive', () => {
  const s = { ...view(1, 20), receptions: [view(1, 20), view(3, -120)] };
  assert.deepEqual(show({}, s).stations.get('TEST-1').network_names, ['APRS VHF']);
});

test('assignments tolerate corrupt storage, reject invalid values, and allow channel zero', () => {
  for (const raw of [null, 'broken', '[]', 'null']) assert.deepEqual(parseNetworkAssignments(raw), {});
  assert.deepEqual(parseNetworkAssignments('{"0":"meshcom","3":"lora-aprs","__proto__":"meshcom","-1":"meshcom","4294967296":"meshcom","4":"guess"}'), { 0: 'meshcom', 3: 'lora-aprs' });
  assert.deepEqual(assignments, { 1: 'aprs-vhf', 2: 'lora-aprs', 3: 'meshcom' });
});

test('a different network position inside the viewport prevents roster pruning', () => {
  const intersects = positions => positions?.some(p => p.lat === 3);
  assert.ok(stationIntersectsBounds({ positions: [point(1, 10)], receptions: [view(3, 20)] }, {}, intersects));
});

const gateOnly = Object.fromEntries(RECEPTION_FILTERS.map(filter => [filter.key, filter.key === 'netLoraIgates']));
const isGate = (seconds = 20) => ({ ...view(0, seconds, { via: 'is', direction: 'IS', last_direct_heard: null }),
  callsign: 'GATE-10', tocall: 'APLRG1', is_lora_igate: true,
  positions: [point(0, seconds, 51, { via: 'is', direction: 'IS' })] });

test('LoRa iGates alone includes recognized Internet gateways without enabling all APRS-IS', () => {
  const gate = isGate();
  const tracker = { ...gate, callsign: 'TRACKER-7', tocall: 'APLRT1', is_lora_igate: false };
  const stations = new Map([[gate.callsign, gate], [tracker.callsign, tracker], ['TEST-1', station]]);
  const result = projectReceptionNetworks(stations, assignments, gateOnly, Date.parse(at(-60)));
  assert.deepEqual([...result.stations.keys()], ['GATE-10']);
  assert.deepEqual(result.stations.get('GATE-10').reception_labels, ['APRS-IS']);
  assert.ok(result.stations.get('GATE-10').is_lora_igate);
  assert.equal(isRfOnly(result.stations.get('GATE-10')), false, 'Internet gateway is not a local RF reception');
  assert.equal(directHeardWithin(result.stations.get('GATE-10'), Date.parse(at(0))), false);
});

test('all 64 source/type selections remain additive without a hidden full-view bypass', () => {
  const gate = isGate();
  const tracker = { ...gate, callsign: 'TRACKER-7', is_lora_igate: false };
  const unknown = { ...view(99, 20), callsign: 'UNKNOWN' };
  const stations = new Map([['TEST-1', station], [gate.callsign, gate], [tracker.callsign, tracker], [unknown.callsign, unknown]]);
  for (let mask = 0; mask < 64; mask++) {
    const flags = Object.fromEntries(RECEPTION_FILTERS.map((n, i) => [n.key, !!(mask & (1 << i))]));
    const result = projectReceptionNetworks(stations, assignments, flags, Date.parse(at(-60)));
    const expected = [];
    if (mask & 7) expected.push('TEST-1');
    if (mask & (8 | 16)) expected.push('GATE-10');
    if (mask & 16) expected.push('TRACKER-7');
    if (mask & 32) expected.push('UNKNOWN');
    assert.deepEqual([...result.stations.keys()].sort(), expected.sort(), `selection ${mask}`);
  }
});

test('LoRa iGate selection excludes objects and expired gateway identities', () => {
  const old = isGate(-120);
  const object = { ...isGate(), callsign: 'OBJECT', is_object: true };
  const stations = new Map([[old.callsign, old], [object.callsign, object]]);
  const result = projectReceptionNetworks(stations, assignments, gateOnly, Date.parse(at(-60)));
  assert.equal(result.stations.size, 0);
  assert.equal(result.trails.size, 0);
});
