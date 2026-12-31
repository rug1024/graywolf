import { toMaidenhead } from './map/maidenhead.js';

export function positionLocator(position) {
  const { lat, lon, valid } = position ?? {};
  if (!valid || !Number.isFinite(lat) || !Number.isFinite(lon) ||
      lat < -90 || lat >= 90 || lon < -180 || lon >= 180) return '';
  return toMaidenhead(lat, lon);
}
