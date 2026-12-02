<script setup lang="ts">
import { computed, onUnmounted, ref, watch } from 'vue'
import type { Discovery, Network, RoomInfo } from './net'
import { discoverableSvg } from './discoverables'
import { NETWORKS, NETWORK_MAX } from './network'
import { POWER_NAMES, powerColor, powerSvg } from './power'
import { RARITY_COLORS, rarityOf } from './rarity'
import { ROAD_NAMES, roadColor, roadSvg } from './roads'
import { pickaxeSvg, svgUrl, terrainOf, terrainSvg, terrainColor, type Terrain } from './roomImage'

// limits: the highest level each of this room's networks may reach, from allLimits().
// discoveries: the world's discoverables, for what kind each one in the room is.
const props = defineProps<{ room: RoomInfo; limits: Record<Network, number>; discoveries: Discovery[] }>()
const emit = defineEmits<{ upgrade: [network: Network]; collect: [name: string] }>()

const kindOf = computed(() => new Map(props.discoveries.map((d) => [d.name, d.kind])))

// How each network's Build line looks, and its Upgrade button's labels.
const LINES: Record<Network, {
  names: string[]
  icon: (level: number) => string
  color: (level: number) => string
  labels: string[] // Upgrade, under construction (followed by the ETA), nothing adjacent, adjacent rooms behind.
}> = {
  roads: {
    names: ROAD_NAMES,
    icon: roadSvg,
    color: roadColor,
    labels: ['Upgrade', 'Building...', 'No adjacent roads', 'Upgrade adjacent roads'],
  },
  power: {
    names: POWER_NAMES,
    icon: powerSvg,
    color: powerColor,
    labels: ['Upgrade', 'Building...', 'No adjacent power', 'Upgrade adjacent power'],
  },
}

const TERRAIN_NAMES: Record<Terrain, string> = { ice: 'ice', grass: 'grassland', desert: 'desert' }
// Ore abundance runs from 0 to 1; shown to players as 0 to 1,000 parts per million.
const PPM_PER_UNIT = 1000

const terrain = computed(() => terrainOf(props.room.temperature))
const oreRarity = computed(() => rarityOf(props.room.ore))
const ppm = computed(() => Math.round(props.room.ore * PPM_PER_UNIT).toLocaleString())

// The clock, ticking every frame while anything is under construction so the progress bars move.
const now = ref(performance.now())
let frame = 0
function tick() {
  now.value = performance.now()
  frame = requestAnimationFrame(tick)
}
watch(
  () => Object.keys(props.room.constructing).length > 0,
  (busy) => {
    cancelAnimationFrame(frame)
    if (busy) tick()
  },
  { immediate: true },
)
onUnmounted(() => cancelAnimationFrame(frame))

// How far along a network's construction job is, from 0 to 1.
function progress(n: Network): number {
  const job = props.room.constructing[n]
  if (!job) return 0
  return Math.min(1, Math.max(0, (now.value - job.startedAt) / job.duration))
}

// How long until a network's construction job finishes, like "1h 2m 3s" or "5s".
function eta(n: Network): string {
  const job = props.room.constructing[n]
  if (!job) return ''
  const s = Math.max(0, Math.ceil((job.startedAt + job.duration - now.value) / 1000))
  const h = Math.floor(s / 3600)
  const m = Math.floor((s % 3600) / 60)
  if (h > 0) return `${h}h ${m}m ${s % 60}s`
  if (m > 0) return `${m}m ${s % 60}s`
  return `${s}s`
}

// What a network's Upgrade button says: why it is disabled, if it is.
function upgradeLabel(n: Network): string {
  const [upgrade, constructing, none, behind] = LINES[n].labels
  if (props.room.constructing[n]) return `${constructing} ${eta(n)}`
  if (props.limits[n] === 0) return none
  if (props.room[n] >= props.limits[n]) return behind
  return upgrade
}
</script>

<template>
  <section class="room-view">
    <h2>Terrain</h2>
    <div class="item">
      <img :src="svgUrl(terrainSvg(room.temperature))" alt="" />
      <span :style="{ color: terrainColor(room.temperature) }">{{ room.temperature }}°F {{ TERRAIN_NAMES[terrain] }}</span>
    </div>
    <div class="item">
      <img :src="svgUrl(pickaxeSvg(oreRarity))" alt="" />
      <span :style="{ color: RARITY_COLORS[oreRarity] }">{{ ppm }} PPM</span>
    </div>

    <!-- One grid shared by every building and discoverable line, so all their buttons are as wide as the widest. -->
    <div class="actions">
      <h2>Buildings</h2>
      <div v-for="n in NETWORKS" :key="n" class="item">
        <img :src="svgUrl(LINES[n].icon(room[n]))" alt="" />
        <span :style="{ color: room[n] > 0 ? LINES[n].color(room[n]) : undefined }">{{ LINES[n].names[room[n]] }}</span>
        <!-- Hidden once fully upgraded. -->
        <button
          v-if="room[n] < NETWORK_MAX[n]"
          class="action"
          :disabled="upgradeLabel(n) !== LINES[n].labels[0]"
          @click="emit('upgrade', n)"
        >
          <!-- Fills the button's background from left to right while under construction. -->
          <span
            v-if="room.constructing[n]"
            class="progress"
            :style="{ width: `${progress(n) * 100}%` }"
            aria-hidden="true"
          />
          <!-- All labels share one grid cell, so the button is always as wide as its longest label.
               The hidden ones only set the width; the shown one is drawn on top. -->
          <span v-for="label in LINES[n].labels" :key="label" class="idle">{{ label }}</span>
          <span>{{ upgradeLabel(n) }}</span>
        </button>
      </div>

      <h2>Discoverables</h2>
      <div v-for="(name, i) in room.discoverables" :key="`${i}:${name}`" class="item">
        <img :src="svgUrl(discoverableSvg(kindOf.get(name) ?? 'tech'))" alt="" />
        <span>{{ name }}</span>
        <button class="action" @click="emit('collect', name)"><span>Collect</span></button>
      </div>
      <p v-if="room.discoverables.length === 0" class="none">Nothing left to discover here</p>
    </div>
  </section>
</template>

<style scoped>
.room-view {
  width: 100%;
  max-width: 440px;
  margin: 12px auto 0;
}
h2 {
  margin: 12px 0 4px;
  font-size: 13px;
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.08em;
  color: #888;
}
.item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 4px 0;
}
img {
  width: 32px;
  height: 32px;
  flex: none;
}
.label {
  width: 6.5em;
  flex: none;
  color: #aaa;
}
.value {
  flex: 1;
}
/* Icon, name and button columns, shared by each building and discoverable line through subgrid. */
.actions {
  display: grid;
  grid-template-columns: auto 1fr auto;
  column-gap: 10px;
}
.actions > h2,
.actions > .none {
  grid-column: 1 / -1;
}
.actions > .item {
  display: grid;
  grid-column: 1 / -1;
  grid-template-columns: subgrid;
}
.none {
  margin: 4px 0;
  color: #777;
}
/* Hidden but still taking up space, so the button's width doesn't change with its label. */
.idle {
  visibility: hidden;
}
.action {
  position: relative;
  isolation: isolate; /* Keeps the progress bar behind the label but in front of the background. */
  overflow: hidden;
  display: inline-grid;
  grid-column: 3; /* Always the button column, even if a line has no name. */
  justify-self: stretch; /* Fills the shared column, so every button is the same width. */
  padding: 6px 12px;
  font: inherit;
  font-size: 14px;
  color: #eee;
  background: #2a2a2a;
  border: 1px solid #555;
  border-radius: 4px;
  cursor: pointer;
}
.action > span:not(.progress) {
  grid-area: 1 / 1;
}
/* No grid area, so it is positioned against the whole button rather than the label's grid cell. */
.action > .progress {
  position: absolute;
  inset: 0 auto 0 0;
  z-index: -1;
  background: #444;
}
.action:hover:not(:disabled) {
  background: #363636;
}
.action:disabled {
  color: #777;
  cursor: default;
}
/* Slightly smaller text on phones, so building names and button labels don't wrap. */
@media (pointer: coarse) {
  .item {
    font-size: 14px;
  }
  .action {
    font-size: 12px;
  }
}
</style>
