import { roadSvg } from './roads'

// Power grid levels, indexed by a room's `power` value.
export const POWER_NAMES = ['No power', 'Low voltage', 'High voltage']
export const MAX_POWER = POWER_NAMES.length - 1

// Each level's fill, and its border a few shades darker. Power lines use the border color.
const COLORS = [
  { fill: '#555', border: '#555' }, // No power: unused on the map.
  { fill: '#FFD84A', border: '#B39200' }, // Low voltage: yellow.
  { fill: '#FF9A2E', border: '#B35A00' }, // High voltage: orange.
]

const level = (power: number) => Math.min(MAX_POWER, Math.max(0, power))

export const powerColor = (power: number) => COLORS[level(power)].fill
export const powerLineColor = (power: number) => COLORS[level(power)].border

const BOLT = 'M9.5 0.5 L2 9.5 L7.5 9.5 L5.5 16.5 L14.5 6.5 L9 6.5 L12.5 0.5 Z'

// A lightning bolt with a thin darker border. It spans about 17×17 units, like the pickaxe.
export function boltShape(power: number): string {
  const { fill, border } = COLORS[level(power)]
  return `<path d="${BOLT}" fill="${fill}" stroke="${border}" stroke-width="1.2" stroke-linejoin="round"/>`
}

// powerSvg returns an icon for a room's power: the bolt, or the dotted empty box of no roads.
export function powerSvg(power: number): string {
  if (level(power) === 0) return roadSvg(0)
  return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 17 17">${boltShape(power)}</svg>`
}
