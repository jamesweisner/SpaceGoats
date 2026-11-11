<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import type { WorldState } from './net'

const props = defineProps<{ state: WorldState }>()
const canvas = ref<HTMLCanvasElement>()

const VIEW = 11 // Rooms across; the avatar is always in the middle one.
const CELL = 40 // CSS pixels per room.
const SIZE = VIEW * CELL

function draw() {
  const el = canvas.value
  if (!el) return
  const dpr = window.devicePixelRatio || 1
  el.width = SIZE * dpr
  el.height = SIZE * dpr
  const ctx = el.getContext('2d')!
  ctx.scale(dpr, dpr)
  ctx.clearRect(0, 0, SIZE, SIZE)

  const { x, y, radius } = props.state
  const half = Math.floor(VIEW / 2)

  // Rooms inside the world boundary, drawn as unexplored dotted boxes.
  ctx.strokeStyle = '#555'
  ctx.setLineDash([3, 3])
  for (let row = 0; row < VIEW; row++) {
    for (let col = 0; col < VIEW; col++) {
      const rx = x + col - half
      const ry = y + row - half
      if (rx * rx + ry * ry > radius * radius) continue
      ctx.strokeRect(col * CELL + 4, row * CELL + 4, CELL - 8, CELL - 8)
    }
  }
  ctx.setLineDash([])

  // Avatar: an orange dot with box corner reticles.
  const cx = half * CELL + CELL / 2
  const cy = half * CELL + CELL / 2
  ctx.fillStyle = ctx.strokeStyle = '#ff8c1a'
  ctx.lineWidth = 2
  ctx.beginPath()
  ctx.arc(cx, cy, 5, 0, Math.PI * 2)
  ctx.fill()
  const r = CELL / 2 - 4
  const arm = 8
  for (const [sx, sy] of [[-1, -1], [1, -1], [-1, 1], [1, 1]]) {
    ctx.beginPath()
    ctx.moveTo(cx + sx * r, cy + sy * (r - arm))
    ctx.lineTo(cx + sx * r, cy + sy * r)
    ctx.lineTo(cx + sx * (r - arm), cy + sy * r)
    ctx.stroke()
  }
}

onMounted(draw)
watch(() => props.state, draw)
</script>

<template>
  <canvas ref="canvas" :style="{ width: '100%', maxWidth: SIZE + 'px', aspectRatio: '1' }" />
</template>

<style scoped>
canvas {
  display: block;
  margin: 0 auto;
  background: #1a1a1a;
}
</style>
