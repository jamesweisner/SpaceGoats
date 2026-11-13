<script setup lang="ts">
import { computed, onMounted, onUnmounted, reactive, ref } from 'vue'
import MapCanvas from './MapCanvas.vue'
import RoomView from './RoomView.vue'
import { connect, newWorld, roomKey, type Dir } from './net'
import { playerId } from './player'

const world = reactive(newWorld())
const connected = ref(false)
const game = connect(playerId(), world, (c) => (connected.value = c))
const me = computed(() => world.players.get(world.you))
// For now the Room View always shows the room you are in.
const myRoom = computed(() => me.value && world.rooms.get(roomKey(me.value.x, me.value.y)))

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
    <MapCanvas v-if="world.ready" :world="world" @move="game.move" />
    <p v-else>Connecting…</p>
    <RoomView v-if="me && myRoom" :room="myRoom" @upgrade-roads="game.upgradeRoads(me.x, me.y)" />
    <p class="status">
      {{ connected ? 'Connected' : 'Disconnected, retrying…' }}
      <span v-if="me">· room ({{ me.x }}, {{ me.y }}) · {{ world.players.size }} online</span>
    </p>
  </main>
</template>

<style scoped>
main {
  max-width: 480px;
  margin: 0 auto;
  padding: 16px;
}
.status {
  text-align: center;
  color: #888;
}
/* On desktop the map grows to fill the whole window, leaving room for the Room View and status line. */
@media (pointer: fine) {
  main {
    max-width: none;
    height: 100vh;
    box-sizing: border-box;
    display: flex;
    flex-direction: column;
  }
  main > :first-child {
    flex: 1;
    min-height: 0;
  }
  .status {
    margin: 8px 0 0;
  }
}
</style>
