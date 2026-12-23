import { test } from 'node:test';
import assert from 'node:assert/strict';
import {
  LAYER_TOGGLES_DEFAULTS,
  parseLayerToggles,
} from './layer-toggles-core.js';

test('parseLayerToggles returns defaults for missing/empty input', () => {
  assert.deepEqual(parseLayerToggles(null), LAYER_TOGGLES_DEFAULTS);
  assert.deepEqual(parseLayerToggles(undefined), LAYER_TOGGLES_DEFAULTS);
  assert.deepEqual(parseLayerToggles(''), LAYER_TOGGLES_DEFAULTS);
});

test('parseLayerToggles returns defaults for corrupt JSON', () => {
  assert.deepEqual(parseLayerToggles('{not valid'), LAYER_TOGGLES_DEFAULTS);
  assert.deepEqual(parseLayerToggles('null'), LAYER_TOGGLES_DEFAULTS);
  assert.deepEqual(parseLayerToggles('42'), LAYER_TOGGLES_DEFAULTS);
  assert.deepEqual(parseLayerToggles('"trails"'), LAYER_TOGGLES_DEFAULTS);
});

test('parseLayerToggles preserves saved values', () => {
  const raw = JSON.stringify({ ...LAYER_TOGGLES_DEFAULTS, trails: false, fixedPoints: false });
  const got = parseLayerToggles(raw);
  assert.equal(got.trails, false);
  assert.equal(got.fixedPoints, false);
  assert.equal(got.stations, true);
});

test('parseLayerToggles merges a partial blob over defaults (forward compat)', () => {
  // An old blob predating the fixedPoints toggle: the missing key must fall
  // back to its default rather than becoming undefined.
  const raw = JSON.stringify({ stations: true, trails: false });
  const got = parseLayerToggles(raw);
  assert.equal(got.trails, false);
  assert.equal(got.fixedPoints, LAYER_TOGGLES_DEFAULTS.fixedPoints);
  assert.equal(got.rfOnly, LAYER_TOGGLES_DEFAULTS.rfOnly);
});

test('parseLayerToggles ignores stale extra keys harmlessly', () => {
  const raw = JSON.stringify({ trails: false, removedLegacyToggle: true });
  const got = parseLayerToggles(raw);
  assert.equal(got.trails, false);
  assert.equal(got.removedLegacyToggle, true); // carried but unread by consumers
  assert.equal(got.stations, true);
});

test('parseLayerToggles defaults the fronts overlay on', () => {
  // Fronts is a new display layer added after the original toggle set, so it
  // must default on for both a fresh browser (null) and an older saved blob
  // that predates the key.
  assert.equal(parseLayerToggles(null).fronts, true);
  assert.equal(parseLayerToggles('{"stations":false}').fronts, true);
});

test('parseLayerToggles never returns the shared defaults object', () => {
  const got = parseLayerToggles(null);
  got.trails = false;
  assert.equal(LAYER_TOGGLES_DEFAULTS.trails, true);
});

test('defaults include directRxHeatmap off with default opacity', () => {
  assert.equal(LAYER_TOGGLES_DEFAULTS.directRxHeatmap, false);
  assert.equal(LAYER_TOGGLES_DEFAULTS.directRxHeatmapOpacity, 0.8);
});

test('parseLayerToggles supplies heatmap defaults for old blobs', () => {
  const raw = JSON.stringify({ stations: true, trails: false });
  const got = parseLayerToggles(raw);
  assert.equal(got.directRxHeatmap, false);
  assert.equal(got.directRxHeatmapOpacity, 0.8);
});

test('new source checkboxes preserve the old full-view and subset preferences', () => {
  for (let mask = 0; mask < 8; mask++) {
    const radioKeys = ['netAprsVhf', 'netLoraAprs', 'netMeshCom'];
    const saved = Object.fromEntries(radioKeys.map((key, i) => [key, !!(mask & (1 << i))]));
    const got = parseLayerToggles(JSON.stringify(saved));
    assert.equal(got.netAprsIs, mask === 7);
    assert.equal(got.netUnassigned, mask === 7);
    assert.equal(got.netLoraIgates, mask === 7);
    for (const key of radioKeys) assert.equal(got[key], saved[key]);
  }
  const fresh = parseLayerToggles(null);
  assert.equal(fresh.netAprsIs, true);
  assert.equal(fresh.netUnassigned, true);
  assert.equal(fresh.netLoraIgates, true);
});

test('explicit source preferences survive reload independently of radio selections', () => {
  const saved = { netAprsVhf: false, netLoraAprs: false, netMeshCom: false, netLoraIgates: false, netAprsIs: true, netUnassigned: false };
  const first = parseLayerToggles(JSON.stringify(saved));
  const second = parseLayerToggles(JSON.stringify(first));
  for (const key of Object.keys(saved)) assert.equal(second[key], saved[key]);
});
