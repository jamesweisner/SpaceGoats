// Status effects stacked on a combatant. The server sends them as a string of
// digits, one per effect in the order of STATUSES, each how many are stacked.

import { svgUrl } from './roomImage'

export type StatusKind = 'buff' | 'nerf'

export const STATUS_TINTS: Record<StatusKind, string> = { buff: '#4CAF50', nerf: '#E53935' }

interface StatusDef {
  name: string
  kind: StatusKind
  shape: string // SVG elements on a 16×16 grid, filled or stroked with currentColor.
}

const POISON = `<path d="M8 1.5A5.5 5.5 0 0 0 2.5 7c0 1.9 1 3.2 2.2 3.9V14h6.6v-3.1c1.2-.7 2.2-2 2.2-3.9A5.5 5.5 0 0 0 8 1.5Z" fill="currentColor"/>
  <path d="M6.5 14v-2M8 14v-2M9.5 14v-2" stroke="#1b1b1b" stroke-width=".7"/>`
const BURN = `<path d="M8 1c1 3 4.5 4.5 4.5 8.5a4.5 4.5 0 0 1-9 0C3.5 7 5 6 5.5 4.5 6.5 6 7 6.5 7.5 7 8 5 8 3 8 1Z" fill="currentColor"/>`
const BLEED = `<path d="M8 1.5S3.5 7 3.5 10a4.5 4.5 0 0 0 9 0C12.5 7 8 1.5 8 1.5Z" fill="currentColor"/>`
const ENSNARE = `<g stroke="currentColor" stroke-width="1" fill="none">
  <path d="M8 1v14M1 8h14M3 3l10 10M13 3 3 13"/>
  <path d="M8 3.5 11.2 4.8 12.5 8 11.2 11.2 8 12.5 4.8 11.2 3.5 8 4.8 4.8Z"/>
  <path d="M8 6 9.4 6.6 10 8 9.4 9.4 8 10 6.6 9.4 6 8 6.6 6.6Z"/>
</g>`
const CHARGE = `<path d="M9.5 1 3.5 9h4l-1 6 6-8h-4Z" fill="currentColor"/>`

export const STATUSES: StatusDef[] = [
  { name: 'Poison', kind: 'nerf', shape: POISON },
  { name: 'Burn', kind: 'nerf', shape: BURN },
  { name: 'Bleed', kind: 'nerf', shape: BLEED },
  { name: 'Ensnare', kind: 'nerf', shape: ENSNARE },
  { name: 'Venom', kind: 'buff', shape: POISON }, // Same shape as poison, tinted as a buff.
  { name: 'Aflame', kind: 'buff', shape: BURN }, // Same shape as burn, tinted as a buff.
  { name: 'Sharp', kind: 'buff', shape: BLEED }, // Same shape as bleed, tinted as a buff.
  { name: 'Charge', kind: 'buff', shape: CHARGE },
]

// statusSvg is a status's icon in its kind's tint.
function statusSvg(def: StatusDef): string {
  return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" color="${STATUS_TINTS[def.kind]}">${def.shape}</svg>`
}

// statusClass is the CSS class that shows a status's icon as a background image.
export const statusClass = (def: StatusDef) => `status-${def.name.toLowerCase()}`

// Each icon's data URL lives once in this stylesheet rather than on every element that shows it.
const sheet = document.createElement('style')
sheet.textContent = STATUSES.map((def) => `.${statusClass(def)} { background-image: url("${svgUrl(statusSvg(def))}") }`).join('\n')
document.head.append(sheet)

// stacks lists the statuses with at least one stacked, and how many.
export function stacks(status: string): { def: StatusDef; count: number }[] {
  return STATUSES.map((def, i) => ({ def, count: Number(status[i] ?? 0) })).filter((s) => s.count > 0)
}
