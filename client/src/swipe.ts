import type { Dir } from './net'

const MIN_DISTANCE = 30 // CSS pixels a finger must travel before a touch counts as a gesture.
const REPEAT_MS = 250 // Drag moves 4 rooms per second. Also how long a touch lasts before it becomes a drag.

function direction(dx: number, dy: number): Dir {
  if (Math.abs(dx) > Math.abs(dy)) return dx > 0 ? 'e' : 'w'
  return dy > 0 ? 's' : 'n'
}

// createSwipe turns touch pointer events into moves:
// - Flick: a quick swipe released within REPEAT_MS moves one room.
// - Drag: a finger held away from where it started moves 4 rooms per second
//   toward wherever it currently points, until it lifts.
export function createSwipe(onMove: (dir: Dir) => void) {
  let pointer: number | null = null
  let startX = 0
  let startY = 0
  let dx = 0
  let dy = 0
  let dragging = false
  let timer: number | undefined

  const farEnough = () => Math.hypot(dx, dy) >= MIN_DISTANCE

  function tick() {
    if (farEnough()) {
      dragging = true
      onMove(direction(dx, dy))
    }
  }

  function stop() {
    clearInterval(timer)
    pointer = null
  }

  return {
    down(e: PointerEvent) {
      if (e.pointerType !== 'touch' || pointer !== null) return
      pointer = e.pointerId
      startX = e.clientX
      startY = e.clientY
      dx = dy = 0
      dragging = false
      ;(e.currentTarget as Element).setPointerCapture(e.pointerId)
      timer = setInterval(tick, REPEAT_MS)
    },
    move(e: PointerEvent) {
      if (e.pointerId !== pointer) return
      dx = e.clientX - startX
      dy = e.clientY - startY
    },
    up(e: PointerEvent) {
      if (e.pointerId !== pointer) return
      stop()
      if (!dragging && farEnough()) onMove(direction(dx, dy))
    },
    cancel(e: PointerEvent) {
      if (e.pointerId === pointer) stop()
    },
    stop,
  }
}
