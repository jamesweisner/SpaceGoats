<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import MapCanvas from './MapCanvas.vue'
import { connect, type Dir, type WorldState } from './net'

const state = ref<WorldState | null>(null)
const connected = ref(false)
const game = connect(
  (s) => (state.value = s),
  (c) => (connected.value = c),
)

// Matched by physical key position (e.code), so WASD works on any keyboard layout.
const keys: Record<string, Dir> = {
  KeyW: 'n', KeyA: 'w', KeyS: 's', KeyD: 'e',
  ArrowUp: 'n', ArrowLeft: 'w', ArrowDown: 's', ArrowRight: 'e',
}
function onKey(e: KeyboardEvent) {
  if (e.ctrlKey || e.metaKey || e.altKey) return // Leave browser shortcuts alone.
  const dir = keys[e.code]
  if (dir) {
    e.preventDefault()
    game.move(dir)
  }
}
onMounted(() => window.addEventListener('keydown', onKey))
onUnmounted(() => window.removeEventListener('keydown', onKey))
</script>

<template>
  <main>
    <MapCanvas v-if="state" :state="state" />
    <p v-else>Connecting…</p>
    <div class="controls">
      <button @click="game.move('n')">N</button>
      <button @click="game.move('w')">W</button>
      <button @click="game.move('e')">E</button>
      <button @click="game.move('s')">S</button>
    </div>
    <p class="status">
      {{ connected ? 'Connected' : 'Disconnected, retrying…' }}
      <span v-if="state">· room ({{ state.x }}, {{ state.y }})</span>
    </p>
  </main>
</template>

<style scoped>
main {
  max-width: 480px;
  margin: 0 auto;
  padding: 16px;
}
.controls {
  display: grid;
  grid-template-columns: repeat(3, 56px);
  grid-template-areas: '. n .' 'w . e' '. s .';
  gap: 4px;
  justify-content: center;
  margin-top: 12px;
}
.controls button {
  height: 44px;
  font-size: 16px;
}
.controls button:nth-child(1) { grid-area: n; }
.controls button:nth-child(2) { grid-area: w; }
.controls button:nth-child(3) { grid-area: e; }
.controls button:nth-child(4) { grid-area: s; }
.status {
  text-align: center;
  color: #888;
}
</style>
