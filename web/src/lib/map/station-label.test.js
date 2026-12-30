import { test } from 'node:test';
import assert from 'node:assert/strict';
import { stationLabelReception, updateStationLabel } from './station-label.js';

const fix = (direction, channel, extra = {}) => ({
  callsign: 'DA6PG-7', positions: [{ lat: 51.5, lon: 7.2, direction, channel, ...extra }],
});

test('Internet ingress stays APRS-IS even for a LoRa station or a retained RF channel', () => {
  const s = fix('IS', 4);
  s.comment = 'LoRa APRS';
  assert.equal(stationLabelReception(s).key, 'is');
  assert.equal(stationLabelReception(s).bg, '#374151');
});

test('the existing VHF and LoRa receive channels get the approved colors', () => {
  assert.equal(stationLabelReception(fix('RX', 1)).bg, '#0057B8');
  const lora = stationLabelReception(fix('RX', 4));
  assert.equal(lora.bg, '#F9A8D4');
  assert.equal(lora.fg, '#000000');
});

test('the plotted RF fix keeps its label despite a newer Internet packet at station level', () => {
  const s = { ...fix('RX', 4), direction: 'IS', via: 'is', channel: 0 };
  assert.equal(stationLabelReception(s).key, 'lora');
});

test('a later status packet on LoRa does not recolor a plotted Internet position', () => {
  const s = { ...fix('IS', 0), direction: 'RX', via: 'rf', channel: 4 };
  assert.equal(stationLabelReception(s).key, 'is');
});

test('own TX, other RF channels and missing ingress stay neutral', () => {
  assert.equal(stationLabelReception(fix('TX', 4)).key, 'tx');
  assert.equal(stationLabelReception(fix('RX', 6)).key, 'unknown');
  assert.equal(stationLabelReception(fix('', 4)).key, 'unknown');
  assert.equal(stationLabelReception(null).key, 'unknown');
});

test('incomplete fix metadata never borrows a channel from a different latest packet', () => {
  const s = { ...fix('RX', undefined), direction: 'RX', channel: 4 };
  assert.equal(stationLabelReception(s).key, 'unknown');
});

test('old history without fix reception metadata can use station-level ingress', () => {
  const s = { positions: [{ lat: 51.5, lon: 7.2 }], via: 'rf', direction: 'RX', channel: 1 };
  assert.equal(stationLabelReception(s).key, 'vhf');
});

test('Internet-to-RF copies identify the actual receiving channel and disclose gating', () => {
  const result = stationLabelReception(fix('RX', 1, { gated: true }));
  assert.equal(result.key, 'vhf');
  assert.match(result.description, /Internet→RF/);
});

test('an existing unmoved label changes color and tooltip when ingress changes', () => {
  const properties = new Map();
  const label = { dataset: {}, style: { setProperty: (k, v) => properties.set(k, v) } };
  updateStationLabel(label, fix('RX', 1));
  updateStationLabel(label, fix('RX', 4));
  assert.equal(label.dataset.reception, 'lora');
  assert.equal(properties.get('--station-label-bg'), '#F9A8D4');
  assert.match(label.title, /LoRa APRS · Ch 4/);
  updateStationLabel(label, fix('IS', 0));
  assert.equal(properties.get('--station-label-bg'), '#374151');
  assert.match(label.title, /APRS-IS/);
});
