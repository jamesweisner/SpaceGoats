export type Dir = 'n' | 's' | 'e' | 'w'

export interface WorldState {
  x: number
  y: number
  radius: number
}

// connect opens the game websocket and reconnects whenever it drops.
// The server always sends a full snapshot, so a reconnect is also a resync.
export function connect(onState: (s: WorldState) => void, onStatus: (connected: boolean) => void) {
  let ws: WebSocket

  function open() {
    const proto = location.protocol === 'https:' ? 'wss' : 'ws'
    ws = new WebSocket(`${proto}://${location.host}/ws`)
    ws.onopen = () => onStatus(true)
    ws.onmessage = (e) => {
      const msg = JSON.parse(e.data)
      if (msg.type === 'state') onState({ x: msg.x, y: msg.y, radius: msg.radius })
    }
    ws.onclose = () => {
      onStatus(false)
      setTimeout(open, 1000)
    }
  }
  open()

  return {
    move(dir: Dir) {
      if (ws.readyState === WebSocket.OPEN) ws.send(JSON.stringify({ type: 'move', dir }))
    },
  }
}
