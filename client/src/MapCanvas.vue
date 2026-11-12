<script setup lang="ts">
import { computed, onUnmounted, ref, watchPostEffect } from 'vue'
import { roomKey, type Dir, type World } from './net'
import { createGestures } from './gestures'
import { roomImage } from './roomImage'

const props = defineProps<{ world: World }>()
const emit = defineEmits<{ move: [dir: Dir] }>()
const canvas = ref<HTMLCanvasElement>()

const SIZE = 440 // CSS pixels across at most; the canvas shrinks to fit narrow screens.
const MIN_VIEW = 5
// Zoomed all the way out shows the whole world plus a one-room border.
const maxView = computed(() => 2 * (props.world.radius + 1) + 1)

// Rooms across the view. Always odd so there is a middle room.
const view = ref(11)
function setView(n: number) {
  const odd = 2 * Math.round((n - 1) / 2) + 1
  view.value = Math.min(maxView.value, Math.max(MIN_VIEW, odd))
}

let pinchView = view.value
const gestures = createGestures({
  move: (dir) => emit('move', dir),
  pinchStart: () => (pinchView = view.value),
  pinch: (scale) => setView(pinchView / scale),
})
onUnmounted(gestures.stop)

// A mouse wheel notch is about 100px of deltaY; trackpads send many small deltas that add up.
let wheelDelta = 0
function onWheel(e: WheelEvent) {
  wheelDelta += e.deltaMode === WheelEvent.DOM_DELTA_LINE ? e.deltaY * 40 : e.deltaY
  while (wheelDelta >= 100) {
    setView(view.value + 2)
    wheelDelta -= 100
  }
  while (wheelDelta <= -100) {
    setView(view.value - 2)
    wheelDelta += 100
  }
}

const UNEXPLORED = '#555'
const YOU = '#ff8c1a'
const OTHERS = '#f2f2f2'

// Room images load asynchronously; bumping this redraws once one is ready.
const imagesLoaded = ref(0)
const onImageLoad = () => imagesLoaded.value++

function draw() {
  const el = canvas.value
  if (!el) return
  imagesLoaded.value // Read so the map redraws when an image finishes loading.
  const { radius, players, rooms, you } = props.world
  const me = players.get(you) ?? { x: 0, y: 0 }

  const dpr = window.devicePixelRatio || 1
  el.width = SIZE * dpr
  el.height = SIZE * dpr
  const ctx = el.getContext('2d')!
  ctx.scale(dpr, dpr)
  ctx.clearRect(0, 0, SIZE, SIZE)

  const n = view.value
  const half = (n - 1) / 2
  const cell = SIZE / n

  // The camera follows you, but stops where the view would go past the one-room border.
  const limit = radius + 1 - half
  const follow = (v: number) => (limit <= 0 ? 0 : Math.max(-limit, Math.min(limit, v)))
  const camX = follow(me.x)
  const camY = follow(me.y)
  const screen = (x: number, y: number) => ({
    left: (x - camX + half) * cell,
    top: (y - camY + half) * cell,
  })

  // Rooms: terrain image when cleared, dotted outline when unexplored, nothing outside the world.
  const gap = Math.max(1, cell * 0.06)
  const inset = cell * 0.12
  ctx.lineWidth = 1
  ctx.strokeStyle = UNEXPLORED
  ctx.setLineDash([Math.max(1, cell / 14), Math.max(1, cell / 14)])
  for (let row = 0; row < n; row++) {
    for (let col = 0; col < n; col++) {
      const x = camX + col - half
      const y = camY + row - half
      if (x * x + y * y > radius * radius) continue
      const room = rooms.get(roomKey(x, y))
      if (room) {
        const img = roomImage(room, onImageLoad)
        if (img) ctx.drawImage(img, col * cell + gap, row * cell + gap, cell - 2 * gap, cell - 2 * gap)
      } else {
        ctx.strokeRect(col * cell + inset, row * cell + inset, cell - 2 * inset, cell - 2 * inset)
      }
    }
  }
  ctx.setLineDash([])

  // Other players: a light dot with a dark outline so it stands out on grass.
  const dot = Math.max(2, cell * 0.12)
  for (const [id, p] of players) {
    if (id === you) continue
    const { left, top } = screen(p.x, p.y)
    ctx.beginPath()
    ctx.arc(left + cell / 2, top + cell / 2, dot, 0, Math.PI * 2)
    ctx.fillStyle = OTHERS
    ctx.fill()
    ctx.lineWidth = 1
    ctx.strokeStyle = '#222'
    ctx.stroke()
  }

  // You: an orange dot with box corner reticles, drawn last so it is on top.
  const { left, top } = screen(me.x, me.y)
  const cx = left + cell / 2
  const cy = top + cell / 2
  ctx.fillStyle = ctx.strokeStyle = YOU
  ctx.lineWidth = Math.max(1, cell * 0.05)
  ctx.beginPath()
  ctx.arc(cx, cy, dot, 0, Math.PI * 2)
  ctx.fill()
  const r = cell / 2 - Math.max(1, cell * 0.08)
  const arm = cell * 0.2
  for (const [sx, sy] of [[-1, -1], [1, -1], [-1, 1], [1, 1]]) {
    ctx.beginPath()
    ctx.moveTo(cx + sx * r, cy + sy * (r - arm))
    ctx.lineTo(cx + sx * r, cy + sy * r)
    ctx.lineTo(cx + sx * (r - arm), cy + sy * r)
    ctx.stroke()
  }
}

// Redraws whenever anything draw() reads changes: players, cleared rooms or zoom.
watchPostEffect(draw)
</script>

<template>
  <div
    class="map"
    :style="{ maxWidth: SIZE + 'px' }"
    @pointerdown="gestures.down"
    @pointermove="gestures.move"
    @pointerup="gestures.up"
    @pointercancel="gestures.cancel"
    @wheel.prevent="onWheel"
  >
    <canvas ref="canvas" />
    <span class="legend keyboard">Use WASD to move</span>
    <span class="legend touch">Swipe to move</span>
  </div>
</template>

<style scoped>
.map {
  position: relative;
  margin: 0 auto;
  touch-action: none; /* Gestures move and zoom the map instead of scrolling or zooming the page. */
  user-select: none;
  -webkit-user-select: none;
  -webkit-touch-callout: none;
}
canvas {
  display: block;
  width: 100%;
  aspect-ratio: 1;
  background: #1a1a1a;
}
.legend {
  position: absolute;
  top: 8px;
  left: 8px;
  font-size: 12px;
  color: #888;
  pointer-events: none;
}
/* Show the touch legend when the main input is a finger rather than a mouse. */
.touch {
  display: none;
}
@media (pointer: coarse) {
  .keyboard {
    display: none;
  }
  .touch {
    display: inline;
  }
}
</style>
