<script setup lang="ts">
import { computed } from 'vue'
import type { Combatant } from './net'
import { svgUrl } from './roomImage'
import { stacks, statusClass } from './statuses'

// selected: whether this card is the chosen target.
const props = defineProps<{ combatant: Combatant; selected?: boolean }>()

// A placeholder portrait for every combatant: a body in silhouette, in a T-pose.
const PORTRAIT_SVG = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64">
  <g fill="#6a6a6a">
    <circle cx="32" cy="11" r="6.5"/>
    <rect x="25" y="19" width="14" height="22" rx="3"/>
    <rect x="5" y="20" width="54" height="5.5" rx="2.75"/>
    <rect x="25.5" y="38" width="5.5" height="23" rx="2.5"/>
    <rect x="33" y="38" width="5.5" height="23" rx="2.5"/>
  </g>
</svg>`

const hpFraction = computed(() => Math.max(0, Math.min(1, props.combatant.hp / props.combatant.maxHp)))
const statuses = computed(() => stacks(props.combatant.status))
</script>

<template>
  <div class="battle-card" :class="{ selected }">
    <img class="portrait" :src="svgUrl(PORTRAIT_SVG)" alt="" />
    <div class="details">
      <div class="title">{{ combatant.name }} ({{ combatant.level }})</div>
      <div class="hp" :aria-label="`${combatant.hp} of ${combatant.maxHp} HP`">
        <span class="fill" :style="{ width: `${hpFraction * 100}%` }" />
        <span class="text">{{ combatant.hp }} / {{ combatant.maxHp }}</span>
      </div>
      <div class="statuses">
        <span v-for="s in statuses" :key="s.def.name" class="status" :title="`${s.def.name} ×${s.count}`">
          <span class="icon" :class="statusClass(s.def)" />
          <span class="count">{{ s.count }}</span>
        </span>
      </div>
    </div>
  </div>
</template>

<style scoped>
.battle-card {
  display: flex;
  gap: 8px;
  padding: 6px;
  background: #222;
  border: 1px solid #444;
  border-radius: 4px;
}
.selected {
  border-color: #ff9a2e;
  box-shadow: 0 0 0 1px #ff9a2e;
}
.portrait {
  width: 44px;
  height: 44px;
  flex: none;
  background: #2c2c2c;
  border-radius: 3px;
}
.details {
  flex: 1;
  min-width: 0;
}
.title {
  overflow: hidden;
  font-size: 14px;
  white-space: nowrap;
  text-overflow: ellipsis;
}
.hp {
  position: relative;
  height: 16px;
  margin-top: 3px;
  overflow: hidden;
  background: #3a1414;
  border-radius: 3px;
}
.fill {
  position: absolute;
  inset: 0 auto 0 0;
  background: #c62828;
}
.text {
  position: relative;
  display: block;
  font-size: 12px;
  line-height: 16px;
  text-align: center;
  font-variant-numeric: tabular-nums;
  color: #fff;
}
.statuses {
  display: flex;
  flex-wrap: wrap;
  gap: 3px;
  min-height: 26px;
  margin-top: 3px;
}
.status {
  position: relative;
  width: 28px;
  height: 28px;
}
.icon {
  display: block;
  width: 28px;
  height: 28px;
  /* Longhands, so the status class's background-image isn't reset. */
  background-position: center;
  background-size: contain;
  background-repeat: no-repeat;
}
/* The stack size, centered over the icon. */
.count {
  position: absolute;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 12px;
  font-weight: 700;
  line-height: 1;
  color: #fff;
  text-shadow: 0 0 2px #000, 0 0 2px #000;
}
</style>
