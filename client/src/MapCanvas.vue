<script setup lang="ts">
import { computed, onMounted, onUnmounted, reactive, ref, watch, watchPostEffect } from 'vue'
import { roomKey, type Dir, type World } from './net'
import { createGestures } from './gestures'
import { allLinks } from './network'
import { roomImage } from './roomImage'

const props = defineProps<{ world: World }>()
const emit = defineEmits<{ move: [dir: Dir] }>()
const canvas = ref<HTMLCanvasElement>()

const MIN_VIEW = 5
const RECENTER_MS = 250
// Zoomed all the way out shows the whole world plus a one-room border.
const maxView = computed(() => 2 * (props.world.radius + 1) + 1)

// Rooms across the canvas's shorter side. Always odd so there is a middle room.
const view = ref(11)
function setView(n: number) {
  const odd = 2 * Math.round((n - 1) / 2) + 1
  view.value = Math.min(maxView.value, Math.max(MIN_VIEW, odd))
  clampCamera()
}

// The canvas's CSS size, tracked so the map can fill whatever space it is given.
const size = reactive({ width: 0, height: 0 })
const resize = new ResizeObserver(([entry]) => {
  size.width = entry.contentRect.width
  size.height = entry.contentRect.height
  clampCamera()
})
onMounted(() => resize.observe(canvas.value!))
onUnmounted(() => resize.disconnect())

const cell = computed(() => Math.min(size.width, size.height) / view.value || 1)

const myPos = () => props.world.players.get(props.world.you) ?? { x: 0, y: 0 }

// The camera is the room coordinate at the canvas center. It may sit between
// rooms while panning, but never so far that the view goes past the one-room border.
const camera = reactive({ ...myPos() })
function clamp(x: number, y: number) {
  const edge = props.world.radius + 1.5
  const axis = (v: number, pixels: number) => {
    const limit = edge - pixels / cell.value / 2
    return limit <= 0 ? 0 : Math.max(-limit, Math.min(limit, v))
  }
  return { x: axis(x, size.width), y: axis(y, size.height) }
}
function clampCamera() {
  Object.assign(camera, clamp(camera.x, camera.y))
}

function pan(dx: number, dy: number) {
  cancelAnimationFrame(frame)
  Object.assign(camera, clamp(camera.x - dx / cell.value, camera.y - dy / cell.value))
}

// When you move, the camera glides back to center on you.
let frame = 0
function recenter() {
  cancelAnimationFrame(frame)
  const from = { ...camera }
  const start = performance.now()
  const step = (now: number) => {
    const me = myPos()
    const to = clamp(me.x, me.y) // Recomputed each frame in case the zoom changes mid-glide.
    const t = Math.min(1, (now - start) / RECENTER_MS)
    const ease = 1 - (1 - t) ** 3
    camera.x = from.x + (to.x - from.x) * ease
    camera.y = from.y + (to.y - from.y) * ease
    if (t < 1) frame = requestAnimationFrame(step)
  }
  frame = requestAnimationFrame(step)
}
watch(() => roomKey(myPos().x, myPos().y), recenter)
onUnmounted(() => cancelAnimationFrame(frame))

let pinchView = view.value
const gestures = createGestures({
  move: (dir) => emit('move', dir),
  pinchStart: () => (pinchView = view.value),
  pinch: (scale) => setView(pinchView / scale),
  pan,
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

  const { width, height } = size
  const dpr = window.devicePixelRatio || 1
  el.width = width * dpr
  el.height = height * dpr
  const ctx = el.getContext('2d')!
  ctx.scale(dpr, dpr)
  ctx.clearRect(0, 0, width, height)

  const c = cell.value
  // Top-left corner of a room in canvas pixels.
  const screen = (x: number, y: number) => ({
    left: width / 2 + (x - camera.x - 0.5) * c,
    top: height / 2 + (y - camera.y - 0.5) * c,
  })
  // How many rooms reach from the center to past each edge.
  const spanX = Math.ceil(width / c / 2) + 1
  const spanY = Math.ceil(height / c / 2) + 1
  const midX = Math.round(camera.x)
  const midY = Math.round(camera.y)

  // Rooms: terrain image when cleared, dotted outline when unexplored, nothing outside the world.
  const gap = Math.max(1, c * 0.06)
  const inset = c * 0.12
  ctx.lineWidth = 1
  ctx.strokeStyle = UNEXPLORED
  const dash = [Math.max(1, c / 14), Math.max(1, c / 14)]
  for (let y = midY - spanY; y <= midY + spanY; y++) {
    for (let x = midX - spanX; x <= midX + spanX; x++) {
      if (x * x + y * y > radius * radius) continue
      const { left, top } = screen(x, y)
      const room = rooms.get(roomKey(x, y))
      if (room) {
        const img = roomImage(room, allLinks(rooms, x, y), onImageLoad)
        if (img) ctx.drawImage(img, left + gap, top + gap, c - 2 * gap, c - 2 * gap)
      } else {
        // Dash only around the outline: Safari applies the canvas line dash to strokes inside SVG images.
        ctx.setLineDash(dash)
        ctx.strokeRect(left + inset, top + inset, c - 2 * inset, c - 2 * inset)
        ctx.setLineDash([])
      }
    }
  }

  // Other players: a light dot with a dark outline so it stands out on grass.
  const dot = Math.max(2, c * 0.12)
  for (const [id, p] of players) {
    if (id === you) continue
    const { left, top } = screen(p.x, p.y)
    ctx.beginPath()
    ctx.arc(left + c / 2, top + c / 2, dot, 0, Math.PI * 2)
    ctx.fillStyle = OTHERS
    ctx.fill()
    ctx.lineWidth = 1
    ctx.strokeStyle = '#222'
    ctx.stroke()
  }

  // You: an orange dot with box corner reticles, drawn last so it is on top.
  const { left, top } = screen(me.x, me.y)
  const cx = left + c / 2
  const cy = top + c / 2
  ctx.fillStyle = ctx.strokeStyle = YOU
  ctx.lineWidth = Math.max(1, c * 0.05)
  ctx.beginPath()
  ctx.arc(cx, cy, dot, 0, Math.PI * 2)
  ctx.fill()
  const r = c / 2 - Math.max(1, c * 0.08)
  const arm = c * 0.2
  for (const [sx, sy] of [[-1, -1], [1, -1], [-1, 1], [1, 1]]) {
    ctx.beginPath()
    ctx.moveTo(cx + sx * r, cy + sy * (r - arm))
    ctx.lineTo(cx + sx * r, cy + sy * r)
    ctx.lineTo(cx + sx * (r - arm), cy + sy * r)
    ctx.stroke()
  }
}

// Redraws whenever anything draw() reads changes: players, cleared rooms, zoom, size or camera.
watchPostEffect(draw)
</script>

<template>
  <div
    class="map"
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
  max-width: 440px;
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
/* With a mouse, the map fills all the space it is given and drags to pan. */
@media (pointer: fine) {
  /* An auto margin would stop the flex parent from stretching the map, so it would shrink to nothing. */
  .map {
    max-width: none;
    width: 100%;
    margin: 0;
    cursor: grab;
  }
  .map:active {
    cursor: grabbing;
  }
  /* Pinned to the map's box, so the canvas takes whatever size the layout gives the map. */
  canvas {
    position: absolute;
    inset: 0;
    height: 100%;
    aspect-ratio: auto;
  }
}
.legend {
  position: absolute;
  top: 8px;
  left: 8px;
  font-size: 12px;
  color: #888;
  /* A thin dark outline keeps the text readable over any terrain color. */
  text-shadow: -1px -1px 0 #000, 1px -1px 0 #000, -1px 1px 0 #000, 1px 1px 0 #000;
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
