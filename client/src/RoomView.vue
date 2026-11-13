<script setup lang="ts">
import { computed } from 'vue'
import type { Network, RoomInfo } from './net'
import { NETWORKS, NETWORK_MAX } from './network'
import { POWER_NAMES, powerColor, powerSvg } from './power'
import { RARITY_COLORS, rarityOf } from './rarity'
import { ROAD_NAMES, roadColor, roadSvg } from './roads'
import { pickaxeSvg, svgUrl, terrainOf, terrainSvg, terrainColor, type Terrain } from './roomImage'

// limits: the highest level each of this room's networks may reach, from allLimits().
const props = defineProps<{ room: RoomInfo; limits: Record<Network, number> }>()
const emit = defineEmits<{ upgrade: [network: Network] }>()

// How each network's Build line looks, and its Upgrade button's labels.
const LINES: Record<Network, {
  names: string[]
  icon: (level: number) => string
  color: (level: number) => string
  labels: string[] // Upgrade, under construction, nothing adjacent, adjacent rooms behind.
}> = {
  roads: {
    names: ROAD_NAMES,
    icon: roadSvg,
    color: roadColor,
    labels: ['Upgrade', 'Under Construction...', 'No adjacent roads', 'Upgrade adjacent roads first'],
  },
  power: {
    names: POWER_NAMES,
    icon: powerSvg,
    color: powerColor,
    labels: ['Upgrade', 'Under Construction...', 'No adjacent power', 'Upgrade adjacent power first'],
  },
}

const TERRAIN_NAMES: Record<Terrain, string> = { ice: 'ice', grass: 'grassland', desert: 'desert' }
// Ore abundance runs from 0 to 1; shown to players as 0 to 1,000 parts per million.
const PPM_PER_UNIT = 1000

const terrain = computed(() => terrainOf(props.room.temperature))
const oreRarity = computed(() => rarityOf(props.room.ore))
const ppm = computed(() => Math.round(props.room.ore * PPM_PER_UNIT).toLocaleString())
// What a network's Upgrade button says: why it is disabled, if it is.
function upgradeLabel(n: Network): string {
  const [upgrade, constructing, none, behind] = LINES[n].labels
  if (props.room.constructing.includes(n)) return constructing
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

    <h2>Buildings</h2>
    <div v-for="n in NETWORKS" :key="n" class="item">
      <img :src="svgUrl(LINES[n].icon(room[n]))" alt="" />
      <span :style="{ color: room[n] > 0 ? LINES[n].color(room[n]) : undefined }">{{ LINES[n].names[room[n]] }}</span>
      <span class="spinner" :class="{ idle: !room.constructing.includes(n) }" aria-hidden="true" />
      <!-- Hidden once fully upgraded. -->
      <button
        v-if="room[n] < NETWORK_MAX[n]"
        class="upgrade"
        :disabled="upgradeLabel(n) !== LINES[n].labels[0]"
        @click="emit('upgrade', n)"
      >
        <!-- All labels share one grid cell, so the button is always as wide as the longest. -->
        <span v-for="label in LINES[n].labels" :key="label" :class="{ idle: label !== upgradeLabel(n) }">{{ label }}</span>
      </button>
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
/* Hidden but still taking up space, so the layout doesn't shift when construction starts or ends. */
.idle {
  visibility: hidden;
}
.spinner {
  width: 14px;
  height: 14px;
  flex: none;
  border: 2px solid #666;
  border-top-color: #ddd;
  border-radius: 50%;
  animation: spin 0.8s linear infinite;
}
@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}
.upgrade {
  display: inline-grid;
  flex: none;
  padding: 6px 12px;
  font: inherit;
  font-size: 14px;
  color: #eee;
  background: #2a2a2a;
  border: 1px solid #555;
  border-radius: 4px;
  cursor: pointer;
}
.upgrade > span {
  grid-area: 1 / 1;
}
.upgrade:hover:not(:disabled) {
  background: #363636;
}
.upgrade:disabled {
  color: #777;
  cursor: default;
}
</style>
