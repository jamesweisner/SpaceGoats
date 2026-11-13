import type { Network, RoomInfo } from './net'
import { boltShape, powerLineColor } from './power'
import { RARITY_COLORS, rarityOf, type Rarity } from './rarity'
import { roadColor } from './roads'

export type Terrain = 'ice' | 'grass' | 'desert'

// Temperature bands in °F: below 32 is ice, 32–80 is grass, above 80 is desert.
const BANDS: Record<Terrain, { from: number; to: number }> = {
  ice: { from: 0, to: 32 },
  grass: { from: 32, to: 80 },
  desert: { from: 80, to: 100 },
}

export function terrainOf(temperature: number): Terrain {
  if (temperature < 32) return 'ice'
  if (temperature <= 80) return 'grass'
  return 'desert'
}

const SHADES = 5 // Shades per terrain, from the band's cold end to its hot end.

// Base color for each terrain, interpolated from the cold end of the band
// (shade 0) to the hot end, as [hue, saturation %, lightness %].
const PALETTE: Record<Terrain, [cold: number[], hot: number[]]> = {
  ice: [[200, 55, 93], [195, 55, 80]],
  grass: [[115, 45, 46], [92, 50, 52]], // Midway is close to the earlier "cleared" green.
  desert: [[45, 65, 72], [30, 60, 60]],
}

function hsl([h, s, l]: number[], darken = 0) {
  return `hsl(${h.toFixed(0)} ${s.toFixed(0)}% ${(l - darken).toFixed(0)}%)`
}

function shadeColor(terrain: Terrain, shade: number): number[] {
  const [cold, hot] = PALETTE[terrain]
  const t = shade / (SHADES - 1)
  return cold.map((c, i) => c + (hot[i] - c) * t)
}

// Top-down texture details on a 64×64 tile.
function texture(terrain: Terrain, stroke: string): string {
  switch (terrain) {
    case 'ice': // Cracks.
      return `<path d="M6 18 L18 25 L15 38 M18 25 L32 21 M38 42 L49 50 L46 61 M49 50 L60 45 M24 52 L30 46"
        fill="none" stroke="${stroke}" stroke-width="1.4" stroke-linejoin="round"/>`
    case 'grass': { // Tufts.
      const tufts = [[12, 22], [30, 14], [22, 42], [46, 36], [10, 56], [40, 56], [54, 22]]
      const d = tufts
        .map(([x, y]) => `M${x - 3} ${y} L${x - 1} ${y - 5} M${x} ${y} L${x} ${y - 6} M${x + 3} ${y} L${x + 1} ${y - 5}`)
        .join(' ')
      return `<path d="${d}" fill="none" stroke="${stroke}" stroke-width="1.4" stroke-linecap="round"/>`
    }
    case 'desert': // Wind ripples in the sand.
      return [18, 34, 50]
        .map((y) => `<path d="M0 ${y} Q16 ${y - 6} 32 ${y} T64 ${y}" fill="none" stroke="${stroke}" stroke-width="1.6"/>`)
        .join('')
  }
}

const PICKAXE = 'M5 1 Q14 2 15 11 M10 6 L2 14'

// A pickaxe in the given color, outlined so it shows up on ice. It spans about 17×17 units.
function pickaxeShape(color: string): string {
  return `<g fill="none" stroke-linecap="round">
    <path d="${PICKAXE}" stroke="#222" stroke-width="4"/>
    <path d="${PICKAXE}" stroke="${color}" stroke-width="2"/>
  </g>`
}

// A small pickaxe in the top-right corner of a room's image.
// Only Epic and Legendary ore is marked, so the notable rooms stand out.
function pickaxe(rarity: Rarity): string {
  if (rarity === 'Common' || rarity === 'Rare') return ''
  return `<g transform="translate(44 3) scale(1.1)">${pickaxeShape(RARITY_COLORS[rarity])}</g>`
}

// pickaxeSvg returns the pickaxe on its own, in any rarity's color, as an icon.
export function pickaxeSvg(rarity: Rarity): string {
  return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 -1 17 17">${pickaxeShape(RARITY_COLORS[rarity])}</svg>`
}

// Where each road direction meets the edge of a 64×64 tile.
const ROAD_ENDS: Record<string, string> = { n: '32 0', e: '64 32', s: '32 64', w: '0 32' }

// Narrow roads from the center to each linked edge, in the road level's color and
// outlined so they show up on ice. One link is a line to that edge, two opposite
// links a line straight across, two adjacent links an L, and all four a cross.
// Square caps fill the corner where segments meet; the tile clips their far ends.
// A road with no links yet is a dot in the center.
function roadsShape(roads: number, links: string): string {
  if (roads <= 0) return ''
  const color = roadColor(roads)
  if (!links) return `<circle cx="32" cy="32" r="3" fill="${color}" stroke="#222" stroke-width="1"/>`
  const d = [...links].map((dir) => `M32 32 L${ROAD_ENDS[dir]}`).join(' ')
  return `<g fill="none" stroke-linecap="square">
    <path d="${d}" stroke="#222" stroke-width="4"/>
    <path d="${d}" stroke="${color}" stroke-width="2"/>
  </g>`
}

// Power lines run between the lightning bolts in neighboring rooms' top-left
// corners, as gentle S-curves. Each curve is defined once, from the west or north
// room's bolt to the east or south room's, and both rooms draw all of it; each
// tile clips it to its own part, so the halves meet seamlessly at the shared edge.
const POWER_LINES: Record<string, string> = {
  e: 'M12 12 C33.3 2 54.7 22 76 12',
  w: 'M-52 12 C-30.7 2 -9.3 22 12 12',
  s: 'M12 12 C2 33.3 22 54.7 12 76',
  n: 'M12 -52 C2 -30.7 22 -9.3 12 12',
}

function powerLines(power: number, links: string): string {
  if (power <= 0 || !links) return ''
  const d = [...links].map((dir) => POWER_LINES[dir]).join(' ')
  return `<path d="${d}" fill="none" stroke="${powerLineColor(power)}" stroke-width="1.5"/>`
}

// A lightning bolt in the top-left corner, the same size as the pickaxe. Rooms without power show nothing.
function bolt(power: number): string {
  if (power <= 0) return ''
  return `<g transform="translate(3 3) scale(1.1)">${boltShape(power)}</g>`
}

// The properties that change how a room looks. Rooms with the same key share an image.
function look(room: Pick<RoomInfo, 'temperature' | 'ore'>) {
  const terrain = terrainOf(room.temperature)
  const { from, to } = BANDS[terrain]
  const within = Math.min(1, Math.max(0, (room.temperature - from) / (to - from)))
  return { terrain, shade: Math.round(within * (SHADES - 1)), rarity: rarityOf(room.ore) }
}

// Network levels and the directions they lead, from allLinks(). Omitted for bare terrain.
type Networks = { roads: number; power: number; links: Record<Network, string> }

function svg(terrain: Terrain, shade: number, rarity: Rarity, net?: Networks): string {
  const base = shadeColor(terrain, shade)
  // Rendered at 128px so it stays sharp on high-DPI screens when zoomed in.
  return `<svg xmlns="http://www.w3.org/2000/svg" width="128" height="128" viewBox="0 0 64 64">
    <rect width="64" height="64" fill="${hsl(base)}"/>
    ${texture(terrain, hsl(base, 12))}
    ${net ? roadsShape(net.roads, net.links.roads) : ''}
    ${net ? powerLines(net.power, net.links.power) : ''}
    ${pickaxe(rarity)}
    ${net ? bolt(net.power) : ''}
  </svg>`
}

// roomSvg returns the SVG markup for a room's top-down image.
// links are the directions its networks lead, from allLinks().
export function roomSvg(room: RoomInfo, links: Record<Network, string>): string {
  const { terrain, shade, rarity } = look(room)
  return svg(terrain, shade, rarity, { roads: room.roads, power: room.power, links })
}

// terrainSvg returns the terrain image for a temperature, without the ore marker.
export function terrainSvg(temperature: number): string {
  const { terrain, shade } = look({ temperature, ore: 0 })
  return svg(terrain, shade, 'Common')
}

// terrainColor returns the terrain image color for text rendering to match the image.
export function terrainColor(temperature: number): string {
  const { terrain, shade } = look({ temperature, ore: 0 })
  return hsl(shadeColor(terrain, shade)) // Ice is near-white, grass green, desert orange.
}

// svgUrl turns SVG markup into a URL for an <img> or Image.
export const svgUrl = (markup: string) => 'data:image/svg+xml;charset=utf-8,' + encodeURIComponent(markup)

const cache = new Map<string, HTMLImageElement>()

// roomImage returns a room's image ready to draw on a canvas, or null while it
// is still loading; onLoad is called when it finishes so the caller can redraw.
// links are the directions its networks lead, from allLinks(). Images are cached
// by everything that changes how they look: terrain, shade, rarity, roads and power.
export function roomImage(room: RoomInfo, links: Record<Network, string>, onLoad: () => void): HTMLImageElement | null {
  const { terrain, shade, rarity } = look(room)
  const key = `${terrain}-${shade}-${rarity}-${room.roads}-${links.roads}-${room.power}-${links.power}`
  let img = cache.get(key)
  if (!img) {
    img = new Image()
    img.onload = onLoad
    img.src = svgUrl(svg(terrain, shade, rarity, { roads: room.roads, power: room.power, links }))
    cache.set(key, img)
  }
  return img.complete && img.naturalWidth > 0 ? img : null
}
