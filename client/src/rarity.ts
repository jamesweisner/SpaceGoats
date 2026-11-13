// Rarity tiers and their colors, shared by every UI element that shows rarity.
export const RARITY_COLORS = {
  Common: '#FFFFFF',
  Rare: '#0070DD',
  Epic: '#A335EE',
  Legendary: '#FF8000',
} as const

export type Rarity = keyof typeof RARITY_COLORS

export const TIERS: Rarity[] = ['Common', 'Rare', 'Epic', 'Legendary']

// rarityOf maps a value from 0 to 1 onto evenly spaced tiers:
// 0–0.25 Common, 0.25–0.5 Rare, 0.5–0.75 Epic, 0.75–1 Legendary.
export function rarityOf(value: number): Rarity {
  return TIERS[Math.min(TIERS.length - 1, Math.max(0, Math.floor(value * TIERS.length)))]
}
