import test from 'node:test';
import assert from 'node:assert/strict';
import { packetLogQuery, createPacketLogLoader } from './packet-log-query.js';

test('packet log search and direction are sent with the requested limit', () => {
  assert.equal(packetLogQuery(), '/packets?limit=100');
  const query = new URLSearchParams(packetLogQuery(' DA6PG-7 ', 'rx', '1000').split('?')[1]);
  assert.equal(query.get('q'), 'DA6PG-7');
  assert.equal(query.get('direction'), 'RX');
  assert.equal(query.get('limit'), '1000');
});

test('free text cannot inject extra query parameters', () => {
  const query = new URLSearchParams(packetLogQuery('DA6PG&limit=0 +ä', 'all').split('?')[1]);
  assert.equal(query.get('q'), 'DA6PG&limit=0 +ä');
  assert.deepEqual(query.getAll('limit'), ['100']);
  assert.equal(query.has('direction'), false);
});

function deferred() {
  let resolve, reject;
  const promise = new Promise((ok, fail) => { resolve = ok; reject = fail; });
  return { promise, resolve, reject };
}

test('late results for a previous filter cannot replace the current search', async () => {
  let current = 'first';
  const first = deferred(), second = deferred(), shown = [];
  let settled = 0;
  const loader = createPacketLogLoader({ getQuery: () => current,
    fetchPackets: query => query === 'first' ? first.promise : second.promise,
    onPackets: rows => shown.push(rows), onSettled: () => settled++ });
  const a = loader.load();
  current = 'second';
  const b = loader.load();
  second.resolve(['second']); await b;
  first.resolve(['first']); await a;
  assert.deepEqual(shown, [['second']]);
  assert.equal(settled, 1);
});

test('polls share an in-flight query and allow a fresh request after completion', async () => {
  const response = deferred();
  let calls = 0;
  const shown = [];
  const loader = createPacketLogLoader({ getQuery: () => 'same',
    fetchPackets: () => { calls++; return response.promise; },
    onPackets: rows => shown.push(rows), onSettled: () => {} });
  const a = loader.load(), b = loader.load();
  assert.equal(a, b);
  response.resolve(['match']); await a;
  assert.equal(calls, 1);
  await loader.load();
  assert.equal(calls, 2);
  assert.equal(shown.length, 2);
});

test('returning to a pending filter works without a polling timer', async () => {
  let current = 'first';
  const first = deferred(), second = deferred(), shown = [];
  const loader = createPacketLogLoader({ getQuery: () => current,
    fetchPackets: query => query === 'first' ? first.promise : second.promise,
    onPackets: rows => shown.push(rows), onSettled: () => {} });
  const a = loader.load();
  current = 'second'; const b = loader.load();
  current = 'first'; const again = loader.load();
  assert.equal(a, again);
  first.resolve(['first']); await again;
  second.resolve(['second']); await b;
  assert.deepEqual(shown, [['first']]);
});

test('leaving the page prevents late UI updates and further loads', async () => {
  const response = deferred();
  let writes = 0, calls = 0;
  const loader = createPacketLogLoader({ getQuery: () => 'same',
    fetchPackets: () => { calls++; return response.promise; },
    onPackets: () => writes++, onSettled: () => writes++ });
  const pending = loader.load();
  await Promise.resolve();
  loader.dispose(); response.resolve(['late']); await pending;
  await loader.load();
  assert.equal(writes, 0);
  assert.equal(calls, 1);
});

test('a failed query settles loading and remains retryable', async () => {
  let calls = 0, settled = 0;
  const loader = createPacketLogLoader({ getQuery: () => 'same',
    fetchPackets: () => { if (!calls++) throw Error('offline'); return []; },
    onPackets: rows => assert.deepEqual(rows, []), onSettled: () => settled++ });
  await loader.load(); await loader.load();
  assert.equal(calls, 2);
  assert.equal(settled, 2);
});
