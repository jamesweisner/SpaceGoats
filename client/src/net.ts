export type Dir = 'n' | 's' | 'e' | 'w'

export interface Pos {
  x: number
  y: number
}

export interface World {
  ready: boolean // False until the first snapshot arrives.
  you: string
  radius: number
  players: Map<string, Pos> // Online players, including you.
  cleared: Set<string> // Room keys from roomKey().
}

export const roomKey = (x: number, y: number) => `${x},${y}`

export function newWorld(): World {
  return { ready: false, you: '', radius: 0, players: new Map(), cleared: new Set() }
}

// connect opens the game websocket and reconnects whenever it drops.
// The server sends a full snapshot on every connect, then only what changed,
// so a reconnect is also a resync. Messages are applied to `world` in place.
export function connect(playerId: string, world: World, onStatus: (connected: boolean) => void) {
  let ws: WebSocket

  function open() {
    const proto = location.protocol === 'https:' ? 'wss' : 'ws'
    ws = new WebSocket(`${proto}://${location.host}/ws?player=${playerId}`)
    ws.onopen = () => onStatus(true)
    ws.onmessage = (e) => apply(world, JSON.parse(e.data))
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

function apply(world: World, msg: any) {
  if (msg.type === 'snapshot') {
    world.you = msg.you
    world.radius = msg.radius
    world.players.clear()
    world.cleared.clear()
    world.ready = true
  } else if (msg.type !== 'update') {
    return
  }
  for (const [id, pos] of Object.entries(msg.players ?? {})) world.players.set(id, pos as Pos)
  for (const id of msg.gone ?? []) world.players.delete(id)
  for (const p of msg.cleared ?? []) world.cleared.add(roomKey(p.x, p.y))
}
