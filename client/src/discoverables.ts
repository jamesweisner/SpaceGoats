import type { Discovery } from './net'

export const KIND_NAMES: Record<Discovery['kind'], string> = { plant: 'Plant samples', tech: 'Technology debris' }

// A green sprig with three leaves, for plant samples.
const PLANT_SVG = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16">
  <path d="M8 15V6" stroke="#5c9e3c" stroke-width="1.2" fill="none"/>
  <path d="M8 6C8 3 9.5 1.5 12 1.5 12 4 10.5 6 8 6Z" fill="#7ccf4e"/>
  <path d="M8 9C8 6.5 6.5 5 4 5 4 7.5 5.5 9 8 9Z" fill="#6bbf45"/>
  <path d="M8 12C8 9.8 9.4 8.5 11.8 8.5 11.8 10.8 10.3 12 8 12Z" fill="#7ccf4e"/>
</svg>`

// A grey cog with a chunk broken out of it, for technology debris.
const TECH_SVG = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16">
  <g fill="#9aa4ad" stroke="#5d656c" stroke-width="0.6">
    <path d="M7 1.5h2l.4 1.8 1.4.6 1.6-1 1.4 1.4-1 1.6.6 1.4 1.8.4v2l-1.8.4-.6 1.4 1 1.6-1.4 1.4-1.6-1-1.4.6L9 14.5H7l-.4-1.8-1.4-.6-1.6 1L2.2 11.7l1-1.6L2.6 8.7 1.5 8.3 5 6Z"/>
    <circle cx="8" cy="8" r="2" fill="#3a3f44"/>
  </g>
  <path d="M1 4l2 .5-.5 1.5Z" fill="#9aa4ad"/>
</svg>`

export const discoverableSvg = (kind: Discovery['kind']) => (kind === 'plant' ? PLANT_SVG : TECH_SVG)
