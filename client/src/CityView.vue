<script setup lang="ts">
import { computed, ref } from 'vue'
import type { Discovery, Sample } from './net'
import { KIND_NAMES, discoverableSvg } from './discoverables'
import { svgUrl } from './roomImage'

const props = defineProps<{ discoveries: Discovery[]; samples: Sample[] }>()

const dialog = ref<HTMLDialogElement>()
defineExpose({ open: () => dialog.value?.showModal() })

const KINDS = Object.keys(KIND_NAMES) as Discovery['kind'][]
const found = computed(() => props.discoveries.reduce((sum, d) => sum + d.found, 0))
const total = computed(() => props.discoveries.reduce((sum, d) => sum + d.found + d.remaining, 0))

// Clicks on the backdrop land on the dialog itself; clicks inside land on its contents.
function onClick(e: MouseEvent) {
  if (e.target === dialog.value) dialog.value.close()
}
</script>

<template>
  <dialog ref="dialog" class="city-view" @click="onClick">
    <header>
      <h1>City</h1>
      <button class="close" aria-label="Close" @click="dialog?.close()">✕</button>
    </header>
    <p class="summary">{{ found }} of {{ total }} discoverables found</p>
    <table v-for="kind in KINDS" :key="kind">
      <thead>
        <tr>
          <th colspan="2">{{ KIND_NAMES[kind] }}</th>
          <th>Found</th>
          <th>Undiscovered</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="d in discoveries.filter((d) => d.kind === kind)" :key="d.name">
          <td class="icon"><img :src="svgUrl(discoverableSvg(kind))" alt="" /></td>
          <td>{{ d.name }}</td>
          <td class="count">{{ d.found }}</td>
          <td class="count">{{ d.remaining }}</td>
        </tr>
      </tbody>
    </table>
    <!-- One sample of each enemy defeated. -->
    <table>
      <thead>
        <tr>
          <th colspan="2">Biological samples</th>
          <th>Collected</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="s in samples" :key="s.class">
          <td class="icon"><img :src="svgUrl(discoverableSvg('plant'))" alt="" /></td>
          <td>{{ s.class }}</td>
          <td class="count">{{ s.count }}</td>
        </tr>
      </tbody>
    </table>
  </dialog>
</template>

<style scoped>
.city-view {
  width: min(440px, calc(100vw - 32px));
  box-sizing: border-box;
  padding: 16px;
  color: #ddd;
  background: #1b1b1b;
  border: 1px solid #555;
  border-radius: 6px;
}
.city-view::backdrop {
  background: rgb(0 0 0 / 60%);
}
header {
  display: flex;
  align-items: center;
  justify-content: space-between;
}
h1 {
  margin: 0;
  font-size: 18px;
}
.close {
  padding: 4px 8px;
  font: inherit;
  color: #aaa;
  background: none;
  border: none;
  cursor: pointer;
}
.close:hover {
  color: #eee;
}
.summary {
  margin: 4px 0 12px;
  color: #888;
}
table {
  width: 100%;
  border-collapse: collapse;
  margin-bottom: 12px;
}
th {
  padding: 4px 0;
  font-size: 13px;
  font-weight: 600;
  text-align: left;
  text-transform: uppercase;
  letter-spacing: 0.08em;
  color: #888;
}
th:nth-child(n + 2) {
  text-align: right;
}
td {
  padding: 2px 0;
}
.icon {
  width: 34px;
}
img {
  display: block;
  width: 24px;
  height: 24px;
}
.count {
  text-align: right;
  font-variant-numeric: tabular-nums;
}
</style>
