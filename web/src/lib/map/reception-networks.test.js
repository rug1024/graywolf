import test from 'node:test';
import assert from 'node:assert/strict';
import { NETWORKS, parseNetworkAssignments, projectReceptionNetworks, stationIntersectsBounds } from './reception-networks.js';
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

test('Internet and unknown channels stay in the default view without false radio labels', () => {
  const s = { ...view(1, 20, { via: 'is', direction: 'IS' }), receptions: undefined };
  s.positions = [point(1, 20, 1, { via: 'is', direction: 'IS' })];
  assert.equal(show({}, s).stations.size, 1);
  assert.deepEqual(show({}, s).stations.get('TEST-1').network_names, []);
  assert.equal(show({ netLoraAprs: false }, s).stations.size, 0);
  assert.equal(show({ netLoraAprs: false }, station, {}).stations.size, 0);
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
