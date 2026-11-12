# Engine Architecture

## Client Communication

Player commands arrive via websocket and are sent to the event queue as they come in. Timers that go off also push to the event queue. A single game thread per world processes these queued events. This game thread keep an outbox for messages to clients and sends them once a persistence layer batch is cut.

A client gets a full `snapshot` message when it connects, then one `update` message per batch containing only what changed (players who moved, came online or went offline, and newly cleared rooms). A client that falls too far behind is disconnected and resyncs from a fresh snapshot when it reconnects.

## Persistence Layer

Game state gets saved to a SQLite database (one per world) in WAL mode and synchronous=NORMAL. This occurs on the game thread. It gets updated with dirty state deltas. The client will reload if they get desynced, including if the server experiences a power loss and therefore rolls back some recent commits. The persistence layer will cut batches when any one of the following criteria are met:

- The event queue is empty.
- The batch hits a size cap of 256 events.
- The batch hits an age cap of 100ms.

Worlds with no connected players leave memory after a grace period of 5 minutes. Connected but idle players get timed out after 10 minutes. Loaded worlds have all game state fully in memory, with no need to SELECT the database to get current game state.

## World Generation

There's a generative algorithm to create all rooms when the player first enters the world.

Most of these are simple numerical values often representing count or quality. For example, if road = 0 that means it's not connected to the road network. 1 means primative roads, 2 means paved, etc. Iron = 0 means no iron ore, 1 means one unit remaining in the ground, 100 means 100 units remaining.

## Permits

Game progression is mainly gated by "permits" (like number of backup avatars you're allowed to have, number of goats you're allowed to birth, etc.), gathering in-situ resources, and expanding the city. Permits can be acquired by making the corporation happy (doing quests and unlocking achievements) or discovering destroyed/broken technology on the map. So exploration is rewarded, and so is expansion/growth. This permit system combines the fun of player choice from your typical skill tree with the excitement and adventure of an open world game.

## Mobs

Mobs have a type { humanoid, quadruped, alien, or bot }. Each type has a specific layout of slots for technology ("tech"). Each type is associated with specific game behavior:

- humanoid is the only playable avatar
- quadrupeds and bots are NPC battle allies
- aliens are battle enemies

Tech can be a gun, armor, tool, or capability enhancement chip. Technology are items that get equipped and can be freely swapped out. Each technology has properties that can be enhanced. So your humanoid may have a flamethrower in his hands and a helmet on his head. The helmet may provide zero or more light level improving attack accuracy. The flame thrower may have zero or more fuel tank expansions to hold more or less fuel.

The player can acquire items up to a weight limit and unload them at any room connected to the system of roads. There is only one system of roads originating at the world's central room. So a room is either connected or not. Adding items to the "city" inventory is gated by the number of supply depos that have been built. The player can build supply depos on any room and it hardly matters where they get built. There's a limit per room but that limit is huge. All improvements (buildings, farms) can be downgraded or removed for a full refund of the invested cost to build. Networked improvements like roads may only be fully removed if they are a terminal node in the network. Construction tasks take time and the player can queue up many constructions in parallel. The max queue size is gated by "construction sites" which can be build as an improvement on any room. Construction speed is gated by "construction bots" which exist in the city inventory. When a construction is finished, a timer is triggered to queued up messages to notify clients of the state change. Timers are game state and get persisted, too.

Mobs ("mobile entities") in this game are passive, not active. They only passively respond to player events. So in a battle when you attack a plant with a flame thrower, it swings it's spike-filled tentacles at you in response to the attack and hits you back. This way a mobile player can put their phone down when life interrupts them. A player's turn in battle also invokes members of their party to take their turn, too. The player can be in a party with other mobs like goats, herding dogs (to make the goats fight), and robots like drones and, eventually, autonomous tanks. The player can only control one avatar at a time, and this avatar can be "destroyed" when it's HP hits zero. They can create new a new one or, better yet, send control to a backup avatar. When you take control of an avatars it activate starting at the center of the map, because there is no actual "location" for items in inventory. The player can choose which of their avatars to swap to at any time, at the cost of moving back to the center of the map.

## Rooms

The game world consists of MUD-style "rooms" on a grid. Each game world is roughly circular on a simple Euclidean grid. So you can move n/s/e/w from and room to its adjacent room, up to the world boundary defined by a geometric radius from the center room. The world is procedurally generated from a set of rules and an initial seed. Rooms have properties like these:

- `isClear`: set once any player has entered the room. Stored as `rooms.is_clear` in SQLite.

- A picture and text description based on properties otherwise invisible to the player.
- Presence of any enemies i.e. alien plants (no enemy animals, this game is vegan)
- Presence of resources like ore deposits, water, treasure, or Earth plants
- Network connections like being connected by roads, power lines, fuel pipes
- Fences and other static defenses
- Goats and their roles producing milk, kids, defense (eating alien plants)
- Specific buildings like farms, storage depos, machine shops, solar panels, etc.
