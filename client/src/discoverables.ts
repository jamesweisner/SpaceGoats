import type { Discovery } from './net'

export const KIND_NAMES: Record<Discovery['kind'], string> = { plant: 'Plant samples', tech: 'Technology debris' }

// A green sprig with three leaves, for plant samples.
const PLANT_SVG = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16">
  <path d="M8 15V6" stroke="#5c9e3c" stroke-width="1.2" fill="none"/>
  <path d="M8 6C8 3 9.5 1.5 12 1.5 12 4 10.5 6 8 6Z" fill="#7ccf4e"/>
  <path d="M8 9C8 6.5 6.5 5 4 5 4 7.5 5.5 9 8 9Z" fill="#6bbf45"/>
  <path d="M8 12C8 9.8 9.4 8.5 11.8 8.5 11.8 10.8 10.3 12 8 12Z" fill="#7ccf4e"/>
</svg>`

// A flat grey eight-toothed cog, for technology debris.
const TECH_SVG = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16">
  <path d="M13.27 6.84L14.93 7.04L14.93 8.96L13.27 9.16L12.55 10.91L13.58 12.22L12.22 13.58L10.91 12.55L9.16 13.27L8.96 14.93L7.04 14.93L6.84 13.27L5.09 12.55L3.78 13.58L2.42 12.22L3.45 10.91L2.73 9.16L1.07 8.96L1.07 7.04L2.73 6.84L3.45 5.09L2.42 3.78L3.78 2.42L5.09 3.45L6.84 2.73L7.04 1.07L8.96 1.07L9.16 2.73L10.91 3.45L12.22 2.42L13.58 3.78L12.55 5.09Z" fill="#9aa4ad" stroke="#5d656c" stroke-width="0.6" stroke-linejoin="round"/>
  <circle cx="8" cy="8" r="2.2" fill="#3a3f44" stroke="#5d656c" stroke-width="0.6"/>
</svg>`

export const discoverableSvg = (kind: Discovery['kind']) => (kind === 'plant' ? PLANT_SVG : TECH_SVG)

// A curling purple tentacle with suckers, for xenolife samples.
export const XENOLIFE_SVG = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16">
  <path d="M2 15C2 8 6 3 10.5 3 14 3 15 6.5 13 7.8 11.5 8.7 10.2 7.5 11 6.6 11.3 7 12.3 7.2 12.8 6.4 13.4 5.3 12.2 4.6 10.6 4.8 7.5 5.2 6 9 6 15Z" fill="#9b59d0" stroke="#5e2f86" stroke-width="0.6" stroke-linejoin="round"/>
  <g fill="#d9b8f2">
    <circle cx="5" cy="12.5" r="0.6"/>
    <circle cx="5.3" cy="9.6" r="0.55"/>
    <circle cx="6.4" cy="7.2" r="0.5"/>
    <circle cx="8.6" cy="4.6" r="0.4"/>
    <circle cx="12.2" cy="4" r="0.3"/>
  </g>
</svg>`
