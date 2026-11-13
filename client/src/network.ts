import { roomKey, type Network, type RoomInfo } from './net'
import { MAX_POWER } from './power'
import { MAX_ROADS } from './roads'

// Roads and power are separate networks with the same rules: each grows from
// the center room, and a room's level may not outclass its neighbors'.
export const NETWORKS: Network[] = ['roads', 'power']
export const NETWORK_MAX: Record<Network, number> = { roads: MAX_ROADS, power: MAX_POWER }

// Each neighbor's direction and offset. North is -y, matching screen coordinates.
const NEIGHBORS = [['n', 0, -1], ['e', 1, 0], ['s', 0, 1], ['w', -1, 0]] as const

const levelAt = (rooms: Map<string, RoomInfo>, x: number, y: number, n: Network) => rooms.get(roomKey(x, y))?.[n] ?? 0

// links returns the directions a room's network leads, such as "ne" or "nesw":
// every neighbor also on that network. It is empty for a room not on it.
export function links(rooms: Map<string, RoomInfo>, x: number, y: number, n: Network): string {
  if (levelAt(rooms, x, y, n) === 0) return ''
  return NEIGHBORS.filter(([, dx, dy]) => levelAt(rooms, x + dx, y + dy, n) > 0)
    .map(([dir]) => dir)
    .join('')
}

// allLinks returns links() for every network.
export function allLinks(rooms: Map<string, RoomInfo>, x: number, y: number): Record<Network, string> {
  return { roads: links(rooms, x, y, 'roads'), power: links(rooms, x, y, 'power') }
}

// limit is the highest level a room's network may reach. The center room's
// goes up to the network's top level; every other room's may not exceed its
// best neighbor's. So a network never outclasses its path back to the center,
// and each is a single network with no islands.
export function limit(rooms: Map<string, RoomInfo>, x: number, y: number, n: Network): number {
  if (x === 0 && y === 0) return NETWORK_MAX[n]
  return Math.max(...NEIGHBORS.map(([, dx, dy]) => levelAt(rooms, x + dx, y + dy, n)))
}

// allLimits returns limit() for every network.
export function allLimits(rooms: Map<string, RoomInfo>, x: number, y: number): Record<Network, number> {
  return { roads: limit(rooms, x, y, 'roads'), power: limit(rooms, x, y, 'power') }
}
