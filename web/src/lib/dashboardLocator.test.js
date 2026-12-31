import test from 'node:test';
import assert from 'node:assert/strict';
import { positionLocator } from './dashboardLocator.js';

test('dashboard locator follows displayed coordinates and valid fix', () => {
  assert.equal(positionLocator({ valid: true, lat: 51.5174, lon: 7.2264 }), 'JO31om');
  assert.notEqual(positionLocator({ valid: true, lat: 52.5174, lon: 7.2264 }), 'JO31om');
  for (const pos of [null, {}, {valid:false, lat:51,lon:7}, {valid:true,lat:NaN,lon:7}, {valid:true,lat:91,lon:7}, {valid:true,lat:51,lon:180}]) assert.equal(positionLocator(pos), '');
});
