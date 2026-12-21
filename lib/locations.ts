/**
 * Ethiopian location catalogue for easy location selection.
 *
 * Cities and Addis Ababa neighborhoods/sub-cities brokers and buyers can
 * pick from a searchable list instead of typing. Coordinates are
 * APPROXIMATE area centres (good enough to prefill a map pin the broker
 * then drags/clicks to the exact spot) — they are not surveyed points.
 *
 * Free-text custom locations stay allowed everywhere this catalogue is
 * used; existing listings with values outside the catalogue keep working.
 */

export interface LocationOption {
  /** Display + stored name, e.g. "Bole" or "Hawassa". */
  name: string;
  /** City the place belongs to (the place itself for cities). */
  city: string;
  kind: 'city' | 'neighborhood';
  /** Approximate centre, for map-pin prefill only. */
  latitude: number;
  longitude: number;
}

function city(name: string, latitude: number, longitude: number): LocationOption {
  return { name, city: name, kind: 'city', latitude, longitude };
}

function area(name: string, latitude: number, longitude: number): LocationOption {
  return { name, city: 'Addis Ababa', kind: 'neighborhood', latitude, longitude };
}

export const ETHIOPIAN_CITIES: LocationOption[] = [
  city('Addis Ababa', 9.03, 38.74),
  city('Dire Dawa', 9.593, 41.866),
  city('Mekelle', 13.497, 39.469),
  city('Gondar', 12.603, 37.452),
  city('Hawassa', 7.062, 38.476),
  city('Bahir Dar', 11.574, 37.361),
  city('Adama', 8.54, 39.27),
  city('Jimma', 7.673, 36.835),
  city('Dessie', 11.133, 39.633),
  city('Jigjiga', 9.35, 42.8),
  city('Shashamane', 7.2, 38.6),
  city('Bishoftu', 8.752, 38.978),
  city('Arba Minch', 6.033, 37.55),
  city('Hosaena', 7.55, 37.85),
  city('Harar', 9.31, 42.118),
  city('Dilla', 6.417, 38.317),
  city('Nekemte', 9.083, 36.55),
  city('Debre Birhan', 9.683, 39.533),
  city('Asella', 7.95, 39.133),
  city('Kombolcha', 11.083, 39.733),
  city('Debre Markos', 10.333, 37.733),
  city('Wolaita Sodo', 6.85, 37.75),
  city('Assosa', 10.067, 34.533),
  city('Gambella', 8.25, 34.583),
  city('Semera', 11.792, 41.008),
  city('Burayu', 9.047, 38.654),
  city('Sebeta', 8.912, 38.626),
  city('Sululta', 9.183, 38.75),
];

/** Addis Ababa sub-cities and well-known neighborhoods. */
export const ADDIS_NEIGHBORHOODS: LocationOption[] = [
  area('Bole', 8.99, 38.79),
  area('Yeka', 9.03, 38.82),
  area('Kirkos', 9.01, 38.76),
  area('Lideta', 9.01, 38.74),
  area('Arada', 9.035, 38.757),
  area('Addis Ketema', 9.035, 38.735),
  area('Kolfe Keranio', 9.02, 38.69),
  area('Nifas Silk-Lafto', 8.96, 38.72),
  area('Akaki Kality', 8.89, 38.79),
  area('Gulele', 9.07, 38.75),
  area('Lemi Kura', 9.02, 38.87),
  area('CMC', 9.02, 38.85),
  area('Summit', 9.01, 38.86),
  area('Ayat', 9.02, 38.89),
  area('Lebu', 8.94, 38.71),
  area('Jemo', 8.94, 38.69),
  area('Gerji', 9.0, 38.81),
  area('Megenagna', 9.02, 38.8),
  area('Piassa', 9.035, 38.75),
  area('Kazanchis', 9.018, 38.765),
  area('Saris', 8.93, 38.76),
  area('Kaliti', 8.91, 38.79),
  area('Tafo', 9.06, 38.86),
  area('Kara', 9.04, 38.87),
  area('Goro', 8.99, 38.84),
  area('Hayat', 9.0, 38.87),
  area('Alem Bank', 8.93, 38.7),
  area('Bethel', 8.92, 38.68),
  area('Koye Feche', 8.89, 38.72),
  area('Bole Michael', 8.98, 38.81),
  area('Old Airport', 8.99, 38.72),
  area('Bisrate Gabriel', 8.995, 38.735),
  area('Wollo Sefer', 9.0, 38.77),
  area('Gotera', 8.98, 38.75),
  area('Kera', 8.97, 38.74),
  area('Mexico', 9.01, 38.745),
  area('Legehar', 9.015, 38.755),
  area('Urael', 9.005, 38.775),
  area('22 Mazoria', 9.02, 38.785),
  area('Kotebe', 9.05, 38.83),
  area('Shiro Meda', 9.06, 38.76),
  area('Entoto', 9.08, 38.76),
  area('Ferensay', 9.045, 38.795),
  area('Meri', 9.03, 38.86),
  area('Haile Garment', 8.92, 38.74),
  area('Lafto', 8.95, 38.71),
  area('Zenebework', 8.97, 38.7),
  area('Asko', 9.03, 38.68),
  area('Winget', 9.04, 38.7),
  area('Kolfe', 9.02, 38.71),
];

/** Every selectable place: Addis neighborhoods first, then cities. */
export const ALL_LOCATIONS: LocationOption[] = [...ADDIS_NEIGHBORHOODS, ...ETHIOPIAN_CITIES];

function normalize(text: string): string {
  return text.trim().toLowerCase().replace(/[-_]+/g, ' ').replace(/\s+/g, ' ');
}

/**
 * Search the catalogue. Prefix matches rank first, then substring matches.
 * An empty query returns the full list (grouped by the caller).
 */
export function searchLocations(
  query: string,
  options: LocationOption[] = ALL_LOCATIONS,
): LocationOption[] {
  const q = normalize(query);
  if (!q) return options;
  const prefix: LocationOption[] = [];
  const substring: LocationOption[] = [];
  for (const option of options) {
    const name = normalize(option.name);
    if (name.startsWith(q)) prefix.push(option);
    else if (name.includes(q)) substring.push(option);
  }
  return [...prefix, ...substring];
}

/** Exact (case-insensitive) catalogue match, or null for custom text. */
export function findLocation(
  name: string,
  options: LocationOption[] = ALL_LOCATIONS,
): LocationOption | null {
  const target = normalize(name);
  if (!target) return null;
  return options.find((o) => normalize(o.name) === target) ?? null;
}
