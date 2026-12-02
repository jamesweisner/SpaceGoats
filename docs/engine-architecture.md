# Engine Architecture

## Client Communication

Player commands arrive via websocket and are sent to the event queue as they come in. Timers that go off also push to the event queue. A single game thread per world processes these queued events. This game thread keep an outbox for messages to clients and sends them once a persistence layer batch is cut.

A client gets a full `snapshot` message when it connects, then one `update` message per batch containing only what changed (players who moved, came online or went offline, and rooms that were newly cleared or otherwise changed, such as roads, power, construction, and discoverables). The snapshot also lists every discoverable with how many have been found and how many remain (`discoveries`), and an update repeats the whole list whenever any count changes. Each room under construction lists, per network, how long ago the job started and how long it takes in total (`elapsed` and `duration`, in milliseconds). The server sends durations rather than timestamps because the server's and client's clocks may not agree; network latency is small enough to ignore. The snapshot and updates also list how many biological samples of each enemy class the city holds (`samples`), in the same way.

Battles have their own messages, sent only to the players in them. A `move` into a room with enemies puts the player in that room's battle instead of moving them. Everyone in a battle gets a `battle` message, with the room and every enemy and player in it, whenever it changes. A player who leaves a battle for any reason (they sent `retreat`, moved away, went offline, were knocked out, or won) gets `battleEnd`. In a batch, each client gets its snapshot or update first, then `battleEnd`, then its current battle, so leaving and rejoining in one batch works. `attack` names a weapon and an enemy's ID rather than its position in the list, so it can't hit the wrong enemy when another player defeats one first. A client ignores `battle` messages between sending `retreat` and getting `battleEnd`, so a battle message already on its way doesn't reopen the Battle View.

A client that falls too far behind is disconnected and resyncs from a fresh snapshot when it reconnects.

## Persistence Layer

Game state gets saved to a SQLite database (one per world) in WAL mode and synchronous=NORMAL. This occurs on the game thread. It gets updated with dirty state deltas. The client will reload if they get desynced, including if the server experiences a power loss and therefore rolls back some recent commits. The persistence layer will cut batches when any one of the following criteria are met:

- The event queue is empty.
- The batch hits a size cap of 256 events.
- The batch hits an age cap of 100ms.

Worlds with no connected players leave memory after a grace period of 5 minutes. Connected but idle players get timed out after 10 minutes. Loaded worlds have all game state fully in memory, with no need to SELECT the database to get current game state.

AGENT NOTE: For now don't bother with migrations. I know when to remove world.db for testing.

## World Generation

There's a generative algorithm to create all rooms when the player first enters the world.

Generation starts by picking a random seed. Every room is generated from that seed, then the seed and all rooms are saved to the world's database; rooms are not regenerated on later loads. See [ADR-0004](adr/0004-seeded-world-generation-and-procedural-room-images.md).

- **Temperature** (°F, whole numbers from 0 to 100) follows a base curve by distance from the center: 65°F at the center, about 20°F at the radial midpoint, and about 90°F at the rim. Smooth noise is added on top so terrain forms regions rather than speckles. The noise grows from nothing at the center to ±15°F at the rim, which keeps the center moderate (60–70°F).
- **Ore abundance** (0 to 1, unspecified units) is `u²` for a uniform random `u`. This skews low: the mean is 1/3, and rarity tiers come out at about 50% Common, 21% Rare, 16% Epic and 13% Legendary.
- **Enemies**: every room but the center gets enemies (see `spawnEnemies` in `server/enemies.go`). The average number per room grows from about one near the center to several at the rim, and their levels rise linearly from 1 at the center to 99 at the rim, with a little random variation. Each enemy's class is picked at random, weighted by how common the class is in the room's zone: the starting area inside the ice ring, ice terrain, beyond the ice, or desert. Each enemy gets an ID unique in the world.
- **Discoverables**: after every room is generated, each copy of each discoverable goes into a uniformly random room other than the center (copies per kind are `discoverableCopies` in `server/discoverables.go`). Rooms are visited in a fixed order so the seed alone decides placement.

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
- `temperature`: °F from 0 to 100. Determines terrain: below 32°F is ice, 32–80°F is grass, above 80°F is desert.
- `ore`: ore abundance from 0 to 1.
- `roads`: quality of all roads in the room, 0 (none) to 4 (Maglev Superhighways). World generation gives the center room 1 and every other room 0.
- `power`: the room's power grid, 0 (disconnected), 1 (low voltage) or 2 (high voltage). World generation gives the center room 1 and every other room 0.
- `discoverables`: names of the discoverables in the room not yet collected, stored as a JSON array in `rooms.discoverables`. Collecting one removes it.
- `enemies`: the alien plants in the room not yet defeated, stored as a JSON array in `rooms.enemies`. Each has its ID, class, level, current HP, status effects and move count (how many times it has been attacked). Max HP isn't stored because it follows from class and level. Status effects are a string of 8 digits, one per effect, each how many are stacked. Defeating one removes it. Enemies are never sent in room messages, only in battle messages.

Players are stored in the `players` table with their room, current HP, XP and status effects (the same 8-digit string). Biological samples are counted per enemy class in the `samples` table.

A battle is only who is fighting over which room, so it lives in memory and isn't saved; a restart ends every battle. A change to a room's enemies marks the room dirty so it is saved, but only cleared rooms are broadcast, so fighting never reveals an unexplored room.

How many of each discoverable players have collected belongs to the world, not a room or player, and is stored in the `discovered` table. Clients send `collect` with a name; the server takes it from the room the player is in, ignoring any position.

A room's properties are only sent to clients once the room is cleared.

- A picture and text description based on properties otherwise invisible to the player.
- Presence of any enemies i.e. alien plants (no enemy animals, this game is vegan)
- Presence of resources like ore deposits, water, treasure, or Earth plants
- Network connections like being connected by roads, power lines, fuel pipes
- Fences and other static defenses
- Goats and their roles producing milk, kids, defense (eating alien plants)
- Specific buildings like farms, storage depos, machine shops, solar panels, etc.

## Construction

Roads and power are separate networks with the same rules. A player can upgrade a cleared room's roads or power by one level. The center room's networks can be upgraded freely; elsewhere a network's level may not exceed the best level of that network among the room's four neighbors. So a network never outclasses its path back to the center, and each stays a single network grown from the center with no islands. An upgrade starts a construction job, saved in the `constructions` table with its network and the time it finishes, and sets a timer that queues an event on the game thread when it's due. Each network's build time per level is set in `buildTimes` in `server/world.go`, and each network in a room builds one job at a time, so a room can build roads and power at once. When the server restarts, it restarts the timers of saved jobs; overdue ones finish right away. Clients see a room's `roads`, `power` and `constructing` (the networks under construction) in room updates.
