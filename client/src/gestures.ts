import type { Dir } from './net'

const MIN_DISTANCE = 30 // CSS pixels a finger must travel before a touch counts as a swipe.
export const REPEAT_MS = 250 // Drag moves 4 rooms per second. Also how long a touch lasts before it becomes a drag.

export interface GestureHandlers {
  move(dir: Dir): void
  pinchStart(): void
  // Current finger spread relative to when the pinch started: above 1 means fingers moved apart.
  pinch(scale: number): void
  // The map was dragged by this many CSS pixels since the last call.
  pan(dx: number, dy: number): void
}

function direction(dx: number, dy: number): Dir {
  if (Math.abs(dx) > Math.abs(dy)) return dx > 0 ? 'e' : 'w'
  return dy > 0 ? 's' : 'n'
}

// createGestures turns touch pointer events into game input:
// - Flick: a quick one-finger swipe released within REPEAT_MS moves one room.
// - Drag: a finger held away from where it started moves 4 rooms per second
//   toward wherever it currently points, until it lifts.
// - Pinch: two fingers zoom, and dragging them pans. A second finger cancels any
//   swipe in progress, and no new swipe starts until every finger has lifted.
// - Mouse: a left-button drag pans.
export function createGestures(h: GestureHandlers) {
  const touches = new Map<number, { x: number; y: number }>()
  let mouse: { id: number; x: number; y: number } | null = null

  let swiping = false
  let startX = 0
  let startY = 0
  let dx = 0
  let dy = 0
  let dragging = false
  let timer: number | undefined

  let pinchDistance = 0 // Finger spread when the pinch started; 0 when not pinching.
  let midX = 0 // Point between the two fingers at the last move, for panning.
  let midY = 0

  const farEnough = () => Math.hypot(dx, dy) >= MIN_DISTANCE

  function tick() {
    if (farEnough()) {
      dragging = true
      h.move(direction(dx, dy))
    }
  }

  function stopSwipe() {
    clearInterval(timer)
    swiping = false
  }

  function spread() {
    const [a, b] = touches.values()
    return Math.hypot(a.x - b.x, a.y - b.y) || 1
  }

  function midpoint() {
    const [a, b] = touches.values()
    return { x: (a.x + b.x) / 2, y: (a.y + b.y) / 2 }
  }

  return {
    down(e: PointerEvent) {
      if (e.pointerType !== 'touch') {
        if (e.button !== 0) return
        ;(e.currentTarget as Element).setPointerCapture(e.pointerId)
        mouse = { id: e.pointerId, x: e.clientX, y: e.clientY }
        return
      }
      ;(e.currentTarget as Element).setPointerCapture(e.pointerId)
      touches.set(e.pointerId, { x: e.clientX, y: e.clientY })
      if (touches.size === 1) {
        swiping = true
        startX = e.clientX
        startY = e.clientY
        dx = dy = 0
        dragging = false
        timer = setInterval(tick, REPEAT_MS)
      } else if (touches.size === 2) {
        stopSwipe()
        pinchDistance = spread()
        ;({ x: midX, y: midY } = midpoint())
        h.pinchStart()
      }
    },
    move(e: PointerEvent) {
      if (mouse?.id === e.pointerId) {
        h.pan(e.clientX - mouse.x, e.clientY - mouse.y)
        mouse.x = e.clientX
        mouse.y = e.clientY
        return
      }
      const t = touches.get(e.pointerId)
      if (!t) return
      t.x = e.clientX
      t.y = e.clientY
      if (swiping) {
        dx = t.x - startX
        dy = t.y - startY
      } else if (pinchDistance > 0 && touches.size === 2) {
        h.pinch(spread() / pinchDistance)
        const mid = midpoint()
        h.pan(mid.x - midX, mid.y - midY)
        ;({ x: midX, y: midY } = mid)
      }
    },
    up(e: PointerEvent) {
      if (mouse?.id === e.pointerId) mouse = null
      if (!touches.delete(e.pointerId)) return
      if (swiping) {
        stopSwipe()
        if (!dragging && farEnough()) h.move(direction(dx, dy))
      }
      if (touches.size < 2) pinchDistance = 0
    },
    cancel(e: PointerEvent) {
      if (mouse?.id === e.pointerId) mouse = null
      if (!touches.delete(e.pointerId)) return
      stopSwipe()
      if (touches.size < 2) pinchDistance = 0
    },
    stop() {
      stopSwipe()
      touches.clear()
      mouse = null
      pinchDistance = 0
    },
  }
}
