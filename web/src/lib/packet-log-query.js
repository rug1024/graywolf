// Search and direction must reach the server before it selects the newest N
// records. Filtering a globally limited response hides infrequent RF stations.
export function packetLogQuery(search = '', direction = 'all', limit = '100') {
  const n = Number(limit);
  const params = new URLSearchParams({ limit: String(Number.isInteger(n) && n >= 0 ? n : 100) });
  const text = search.trim();
  if (text) params.set('q', text);
  const dir = direction.toUpperCase();
  if (['RX', 'TX', 'IS'].includes(dir)) params.set('direction', dir);
  return `/packets?${params}`;
}

// Avoid overlapping polls of the same query and ignore responses for a filter
// the operator has since changed. Filter changes still work with polling off.
export function createPacketLogLoader({ getQuery, fetchPackets, onPackets, onSettled }) {
  const pending = new Map();
  let disposed = false;
  return {
    load() {
      if (disposed) return Promise.resolve();
      const query = getQuery();
      if (pending.has(query)) return pending.get(query);
      const task = Promise.resolve()
        .then(() => fetchPackets(query))
        .then(packets => {
          if (!disposed && query === getQuery()) onPackets(packets || []);
        })
        // The API client owns connection/error state, just as on other pages.
        .catch(() => {})
        .finally(() => {
          pending.delete(query);
          if (!disposed && query === getQuery()) onSettled();
        });
      pending.set(query, task);
      return task;
    },
    dispose() { disposed = true; },
  };
}
