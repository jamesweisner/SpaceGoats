import { roomKey, type RoomInfo } from './net'
import { RARITY_COLORS, TIERS } from './rarity'

// Road quality levels, indexed by a room's `roads` value. Levels 1–4 use the rarity colors in order.
export const ROAD_NAMES = ['No roads', 'Primitive paths', 'Paved roads', 'Shipping railways', 'Maglev superhighways']
export const MAX_ROADS = ROAD_NAMES.length - 1

// Same color as the map's unexplored-room outline.
const NONE_COLOR = '#555'

export function roadColor(roads: number): string {
  return roads > 0 ? RARITY_COLORS[TIERS[roads - 1]] : NONE_COLOR
}

// Line art for each level on a 32×32 tile, drawn with stroke `c`.
const GLYPHS: ((c: string) => string)[] = [
  // No roads: the dotted empty box of an unexplored room.
  (c) => `<rect x="4" y="4" width="24" height="24" fill="none" stroke="${c}" stroke-dasharray="2.3 2.3"/>`,
  // Primitive paths: a winding dotted trail.
  (c) => `<path d="M12 30 C6 22 22 18 18 10 S14 3 16 2" fill="none" stroke="${c}" stroke-width="2.5"
    stroke-linecap="round" stroke-dasharray="0.1 4.5"/>`,
  // Paved roads: two edges and a dashed center line.
  (c) => `<g fill="none" stroke="${c}" stroke-width="2">
    <path d="M9 2 V30 M23 2 V30"/><path d="M16 4 V28" stroke-dasharray="4 4"/></g>`,
  // Shipping railways: two rails on ties.
  (c) => `<g fill="none" stroke="${c}" stroke-width="2">
    <path d="M12 2 V30 M20 2 V30"/><path d="M8 5 H24 M8 11 H24 M8 17 H24 M8 23 H24 M8 29 H24" stroke-width="1.5"/></g>`,
  // Maglev superhighways: an enclosed guideway with speed chevrons.
  (c) => `<g fill="none" stroke="${c}" stroke-width="2" stroke-linejoin="round" stroke-linecap="round">
    <rect x="9" y="2" width="14" height="28" rx="3"/><path d="M12 14 L16 10 L20 14 M12 22 L16 18 L20 22"/></g>`,
]

// roadSvg returns an icon for a room's road quality.
export function roadSvg(roads: number): string {
  const level = Math.min(MAX_ROADS, Math.max(0, roads))
  return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 32 32">${GLYPHS[level](roadColor(level))}</svg>`
}

// Each neighbor's direction and offset. North is -y, matching screen coordinates.
const NEIGHBORS = [['n', 0, -1], ['e', 1, 0], ['s', 0, 1], ['w', -1, 0]] as const

const hasRoads = (rooms: Map<string, RoomInfo>, x: number, y: number) => (rooms.get(roomKey(x, y))?.roads ?? 0) > 0

// roadLinks returns the directions a room's roads lead, such as "ne" or "nesw":
// every neighbor that also has roads. It is empty for a room without roads.
export function roadLinks(rooms: Map<string, RoomInfo>, x: number, y: number): string {
  if (!hasRoads(rooms, x, y)) return ''
  return NEIGHBORS.filter(([, dx, dy]) => hasRoads(rooms, x + dx, y + dy))
    .map(([dir]) => dir)
    .join('')
}

// roadLimit is the highest level a room's roads may reach. The center room's
// roads go up to MAX_ROADS; every other room's may not exceed its best
// neighbor's. So roads never outclass their path back to the center, and
// there is one network with no islands.
export function roadLimit(rooms: Map<string, RoomInfo>, x: number, y: number): number {
  if (x === 0 && y === 0) return MAX_ROADS
  return Math.max(...NEIGHBORS.map(([, dx, dy]) => rooms.get(roomKey(x + dx, y + dy))?.roads ?? 0))
}
