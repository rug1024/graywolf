// Presentation only: use reception metadata for the plotted fix. The cache's
// existing RF preference stays authoritative; this never filters or rewrites data.
export const MAP_LABEL_SOURCES = Object.freeze([
  { key: 'is', label: 'APRS-IS', bg: '#374151', fg: '#FFFFFF' },
  { key: 'vhf', label: 'VHF APRS', bg: '#0057B8', fg: '#FFFFFF' },
  { key: 'lora', label: 'LoRa APRS', bg: '#F9A8D4', fg: '#000000' },
]);

const NEUTRAL = { key: 'unknown', label: 'Other / unknown', bg: '#64748B', fg: '#FFFFFF' };
const OWN_TX = { ...NEUTRAL, key: 'tx', label: 'Own TX' };

export function stationLabelReception(station) {
  const pos = station?.positions?.[0];
  // Old history may lack fix-level reception metadata. Only then fall back
  // to the station; never mix the latest packet's channel into a known fix.
  const packet = pos?.direction || pos?.via ? pos : station;
  const direction = String(packet?.direction || '').toUpperCase();
  const via = String(packet?.via || '').toLowerCase();
  const channel = Number(packet?.channel || 0);
  let style = NEUTRAL;
  if (direction === 'TX') style = OWN_TX;
  else if (direction === 'IS' || via === 'is') style = MAP_LABEL_SOURCES[0];
  else if (direction === 'RX' || via === 'rf') {
    // Operator's existing radio channels, not a new network assignment UI.
    if (channel === 1) style = MAP_LABEL_SOURCES[1];
    else if (channel === 4) style = MAP_LABEL_SOURCES[2];
  }
  const channelText = channel > 0 && style.key !== 'is' ? ` · Ch ${channel}` : '';
  const gatedText = packet?.gated && direction === 'RX' ? ' · Internet→RF' : '';
  return { ...style, description: `${style.label}${channelText}${gatedText}` };
}

export function updateStationLabel(label, station) {
  const source = stationLabelReception(station);
  label.dataset.reception = source.key;
  label.style.setProperty('--station-label-bg', source.bg);
  label.style.setProperty('--station-label-fg', source.fg);
  label.title = `${station.callsign} — Plotted position: ${source.description}`;
}
