export type Dir = 'n' | 's' | 'e' | 'w'
export type Network = 'roads' | 'power'

export interface Pos {
  x: number
  y: number
}

// What the server reveals about a cleared room.
export interface RoomInfo {
  temperature: number // °F, 0 to 100.
  ore: number // Ore abundance, 0 to 1.
  roads: number // Road quality, 0 (none) to 4.
  power: number // Power grid, 0 (disconnected) to 2 (high voltage).
  constructing: Partial<Record<Network, Job>> // Networks with an upgrade under construction.
  discoverables: string[] // Names of the discoverables here that nobody has collected yet.
}

// How many of one discoverable players have found in this world, and how many are still out there.
export interface Discovery {
  name: string
  kind: 'plant' | 'tech'
  found: number
  remaining: number
}

// How many biological samples of one enemy class the city holds.
export interface Sample {
  class: string
  count: number
}

// One side's member in a battle: an enemy or a player.
export interface Combatant {
  id: number | string // Enemies have numbers, players their player id.
  name: string // A player's name, or an enemy's class.
  level: number
  hp: number
  maxHp: number
  status: string // One digit per status effect: how many are stacked. See statuses.ts.
}

// A battle over a room with enemies, as the server last described it.
export interface Battle {
  x: number
  y: number
  enemies: Combatant[]
  players: Combatant[]
}

export const WEAPONS = ['Flamethrower', 'Laser Sickle', 'Weed Eater'] as const
export type Weapon = (typeof WEAPONS)[number]

// A construction job, timed by this client's own clock because the server's may not agree with it.
export interface Job {
  startedAt: number // performance.now() when the job started, worked out from how long ago the server says that was.
  duration: number // Milliseconds.
}

export interface World {
  ready: boolean // False until the first snapshot arrives.
  you: string
  radius: number
  players: Map<string, Pos> // Online players, including you.
  rooms: Map<string, RoomInfo> // Cleared rooms only, keyed by roomKey().
  discoveries: Discovery[] // Every discoverable, in the order to show them.
  samples: Sample[] // Every enemy class, in the order to show them.
  battle: Battle | null // The battle you are in, if any.
}

export const roomKey = (x: number, y: number) => `${x},${y}`

export function newWorld(): World {
  return { ready: false, you: '', radius: 0, players: new Map(), rooms: new Map(), discoveries: [], samples: [], battle: null }
}

// connect opens the game websocket and reconnects whenever it drops.
// The server sends a full snapshot on every connect, then only what changed,
// so a reconnect is also a resync. Messages are applied to `world` in place.
export function connect(playerId: string, world: World, onStatus: (connected: boolean) => void) {
  let ws: WebSocket
  // After you retreat, battle messages already on their way are ignored until
  // the server confirms with battleEnd, so the Battle View doesn't reopen.
  const net = { retreating: false }

  function open() {
    const proto = location.protocol === 'https:' ? 'wss' : 'ws'
    ws = new WebSocket(`${proto}://${location.host}/ws?player=${playerId}`)
    ws.onopen = () => onStatus(true)
    ws.onmessage = (e) => apply(world, net, JSON.parse(e.data))
    ws.onclose = () => {
      onStatus(false)
      setTimeout(open, 1000)
    }
  }
  open()

  const send = (cmd: object) => {
    if (ws.readyState === WebSocket.OPEN) ws.send(JSON.stringify(cmd))
  }
  return {
    move: (dir: Dir) => send({ type: 'move', dir }),
    upgrade: (x: number, y: number, network: Network) => send({ type: 'upgrade', network, x, y }),
    // Always collects from the room you are in.
    collect: (name: string) => send({ type: 'collect', name }),
    // Always in the battle you are in.
    attack: (weapon: Weapon, target: number) => send({ type: 'attack', weapon, target }),
    retreat: () => {
      if (!world.battle) return
      world.battle = null
      net.retreating = true
      send({ type: 'retreat' })
    },
  }
}

function apply(world: World, net: { retreating: boolean }, msg: any) {
  if (msg.type === 'battle') {
    if (!net.retreating) {
      const { x, y, enemies, players } = msg
      world.battle = {
        x,
        y,
        enemies: enemies.map((e: any) => ({ ...e, name: e.class })),
        players,
      }
    }
    return
  }
  if (msg.type === 'battleEnd') {
    world.battle = null
    net.retreating = false
    return
  }
  if (msg.type === 'snapshot') {
    world.you = msg.you
    world.radius = msg.radius
    world.players.clear()
    world.rooms.clear()
    world.battle = null // The server ends your battles when you go offline.
    net.retreating = false
    world.ready = true
  } else if (msg.type !== 'update') {
    return
  }
  for (const [id, pos] of Object.entries(msg.players ?? {})) world.players.set(id, pos as Pos)
  for (const id of msg.gone ?? []) world.players.delete(id)
  if (msg.discoveries) world.discoveries = msg.discoveries
  if (msg.samples) world.samples = msg.samples
  const now = performance.now()
  for (const r of msg.rooms ?? []) {
    // The server says how long ago each job started rather than when, so clock differences don't matter.
    const constructing: RoomInfo['constructing'] = {}
    for (const [n, p] of Object.entries(r.constructing ?? {}) as [Network, any][]) {
      constructing[n] = { startedAt: now - p.elapsed, duration: p.duration }
    }
    world.rooms.set(roomKey(r.x, r.y), {
      temperature: r.temperature,
      ore: r.ore,
      roads: r.roads,
      power: r.power,
      constructing,
      discoverables: r.discoverables ?? [],
    })
  }
}
