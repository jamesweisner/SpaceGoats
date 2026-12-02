<script setup lang="ts">
import { computed, onMounted, onUnmounted, reactive, ref } from 'vue'
import BattleView from './BattleView.vue'
import CityView from './CityView.vue'
import MapCanvas from './MapCanvas.vue'
import RoomView from './RoomView.vue'
import { REPEAT_MS } from './gestures'
import { connect, newWorld, roomKey, type Dir } from './net'
import { playerId } from './player'
import { allLimits } from './network'

const world = reactive(newWorld())
const connected = ref(false)
const game = connect(playerId(), world, (c) => (connected.value = c))
const me = computed(() => world.players.get(world.you))
// For now the Room View always shows the room you are in.
const myRoom = computed(() => me.value && world.rooms.get(roomKey(me.value.x, me.value.y)))
const cityView = ref<InstanceType<typeof CityView>>()

// While the Battle View is open you can't move; retreat first.
function move(dir: Dir) {
  if (!world.battle) game.move(dir)
}

// Matched by physical key position (e.code), so WASD works on any keyboard layout.
const keys: Record<string, Dir> = {
  KeyW: 'n', KeyA: 'w', KeyS: 's', KeyD: 'e',
  ArrowUp: 'n', ArrowLeft: 'w', ArrowDown: 's', ArrowRight: 'e',
}
// Keys move at most 4 rooms per second, the same rate as a touch drag.
// Taps that come sooner are queued and played out at that rate; held-key
// repeats that come sooner are dropped, so letting go stops right away.
let lastKeyMove = -Infinity
let keyQueue: Dir[] = []
let keyTimer: number | undefined

function playKeyQueue() {
  keyTimer = undefined
  if (world.battle) keyQueue = [] // Moves queued before the battle began are dropped.
  if (keyQueue.length === 0) return
  const wait = lastKeyMove + REPEAT_MS - performance.now()
  if (wait > 0) {
    keyTimer = setTimeout(playKeyQueue, wait)
    return
  }
  lastKeyMove = performance.now()
  move(keyQueue.shift()!)
  if (keyQueue.length > 0) keyTimer = setTimeout(playKeyQueue, REPEAT_MS)
}

function onKey(e: KeyboardEvent) {
  if (e.ctrlKey || e.metaKey || e.altKey) return // Leave browser shortcuts alone.
  const dir = keys[e.code]
  if (!dir || world.battle) return
  e.preventDefault()
  if (e.repeat && (keyQueue.length > 0 || performance.now() - lastKeyMove < REPEAT_MS)) return
  keyQueue.push(dir)
  if (keyTimer === undefined) playKeyQueue()
}
onMounted(() => window.addEventListener('keydown', onKey))
onUnmounted(() => {
  window.removeEventListener('keydown', onKey)
  clearTimeout(keyTimer)
})
</script>

<template>
  <main>
    <MapCanvas v-if="world.ready" :world="world" @move="move" />
    <p v-else>Connecting…</p>
    <RoomView
      v-if="me && myRoom"
      :room="myRoom"
      :limits="allLimits(world.rooms, me.x, me.y)"
      :discoveries="world.discoveries"
      @upgrade="(network) => game.upgrade(me!.x, me!.y, network)"
      @collect="game.collect" />
    <p class="status">
      {{ connected ? 'Connected' : 'Disconnected, retrying…' }}
      <span v-if="me">· room ({{ me.x }}, {{ me.y }}) · {{ world.players.size }} online</span>
      <button v-if="world.ready" class="open-city" @click="cityView?.open()">City</button>
    </p>
    <CityView ref="cityView" :discoveries="world.discoveries" :samples="world.samples" />
    <BattleView :battle="world.battle" @attack="game.attack" @retreat="game.retreat" />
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
.open-city {
  margin-left: 8px;
  padding: 2px 10px;
  font: inherit;
  color: #eee;
  background: #2a2a2a;
  border: 1px solid #555;
  border-radius: 4px;
  cursor: pointer;
}
.open-city:hover {
  background: #363636;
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
