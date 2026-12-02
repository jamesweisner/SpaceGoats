# Gameplay

# Login

User clicks the login button and is handed over to Google's oAuth workflow.

When they get handed back the page reloads to show the [World Page](user-interface.md#world-page).

Until OAuth is built, each browser generates a random UUID on first visit and keeps it in localStorage as its player id. This identifies a device but doesn't authenticate it. Tabs in the same browser share a player; a private window or another browser is a different player.

# New World

When a new player joins a new world is generated for them automatically. We want a low friction user funnel.

The new world will just be called "My First World" for now. Eventually we'll improve this UX so they can give it a meaningful name.

# Onboarding

AGENT NOTE: Game hints for new players. Coming soon.

# Map Movement

AGENT NOTE: How the player interacts with the world map.

The player moves their avatar one room at a time: north, south, east or west.

| Direction | Keyboard   |
|-----------|------------|
| North     | W or ↑     |
| West      | A or ←     |
| South     | S or ↓     |
| East      | D or →     |

Keys move at most 4 rooms per second, the same rate as a touch drag; holding a key moves at that rate. Quick taps are queued and played out at that rate, so none are lost.

WASD keys are matched by physical position, so they work on non-QWERTY keyboard layouts too (for example ZQSD on AZERTY). Keys pressed with Ctrl, Alt or Cmd are ignored so browser shortcuts keep working.

On touch screens, gestures on the Map View move the avatar in the cardinal direction closest to the gesture:

- **Flick:** a quick swipe moves one room.
- **Drag:** holding a finger away from where it touched down moves 4 rooms per second, until the finger lifts. Sliding the finger around changes direction mid-drag.

A move past the world boundary is rejected and the avatar stays put.

A room with enemies can't be entered until they are all defeated: trying to move into one opens the [Battle View](user-interface.md#battle-view) instead (see [Battle Mechanics](#battle-mechanics)). Entering a room clears it (see `isClear` in [Rooms](engine-architecture.md#rooms)). Cleared rooms belong to the world, so a room cleared by any player is clear for everyone in that co-op world.

## Zoom

Scrolling the mouse wheel or pinching with two fingers zooms the Map View. The view is always an odd number of rooms across, from 5×5 (zoomed in) to the world's width plus a one-room border on each side (53×53 for a 51×51 world), which shows the whole map.

The camera keeps the avatar centered, except near the world's edge, where it stops at the one-room border so the view isn't mostly empty space.

# City Management

AGENT NOTE: How the player interacts with the city. Coming soon.

## Discoverables

Discoverables are items scattered across the map for players to find while exploring: plant samples and technology debris. The kinds of each are listed in `discoverables` in `server/discoverables.go`. Each world holds the same number of copies of every kind, placed in random rooms outside the center when the world is generated; a room may hold several.

A player collects a discoverable in the room they are in with the Collect button in the [Room View](user-interface.md#room-view). Collecting is instant, removes it from the room for everyone, and adds one to the world's count for that kind. Defeating an enemy also gives the city a biological sample of its class (see [Battle Mechanics](#battle-mechanics)). Counts belong to the co-op world, not to a player. Every discoverable collected will count towards unlocking things; for now the game only tracks the counts, shown in the [City View](user-interface.md#city-view).

# Battle Mechanics

AGENT NOTE: How the player engages in combat with alien plants.

Most rooms hold alien plants, and a room can't be entered until all of its enemies are defeated. Trying to move into such a room starts a battle for it instead: the player stays put and the [Battle View](user-interface.md#battle-view) opens. Every player trying to enter the same room is in the same battle, wherever they came from.

Battle is entirely player driven. Plants only fight back: each time a player attacks an enemy with a weapon (Flamethrower, Laser Sickle or Weed Eater), that enemy counterattacks the same player in the same turn, even if the attack killed it. A player can leave the battle at any time by closing the Battle View, or by moving somewhere else.

- **Damage** is `W × V × L`, rounded down: the attack's raw damage `W`, the defender's vulnerability `V` (always 1 until vulnerabilities are added), and the level disparity `L`. `L` is 1 for equal levels and changes by 2% per level the attacker is above or below the defender, between 0.04 and 2.96. Weapon damage is `weapons` in `server/battle.go`; the formula's constants are in `server/enemies.go`.
- **HP**: an enemy's max HP is `100 × √level × health pool`, rounded down. Every player has the same max HP and level for now (`playerMaxHP` and `playerLevel` in `server/battle.go`).
- **Counterattacks** are scripted per enemy class (`Attacks` in `enemyClasses` in `server/enemies.go`). An enemy's move count, how many times it has been attacked, picks its next one. Most classes have one basic attack; the Venombulb erupts on its first counterattack and slashes after that. Each attack has a chance to stack nerfs on the player.
- **Status effects** stack up to 9 of each. There are four nerfs (poison, burn, bleed, ensnare) and four buffs (venom, aflame, sharp, charge). For now they are only tracked and shown; they don't change anything yet.
- **Defeating an enemy** removes it for good. The city gets one biological sample of its class, and every player in the battle gets XP equal to the enemy's level times its health pool, rounded down.
- **Winning**: when no enemies are left, the battle ends and every player still in it moves into the room.
- **Knocked out**: a player whose HP reaches zero leaves the battle and wakes up in the center room with full HP and no status effects.

## Enemies

Enemy classes, and how common each is in each part of the world, are listed in `enemyClasses` in `server/enemies.go`.

| Class       | Description | Found | Health pool |
|-------------|-------------|-------|-------------|
| Snarevine   | A thorny creeping vine that wraps around anything it touches. Ensnares, sometimes bleeds. | Everywhere, most of all the starting area | Low |
| Venombulb   | A rosette of leaves that erupts in toxic gas, then writhes and slashes. Poisons first, then light slashes that may bleed. | Mostly the starting area, out to the ice but not beyond | Medium |
| Opuntillery | Walls of cactus that shoot razor-sharp spines. Bleeds, sometimes poisons. | Mostly the ice | High |
| Munchiplua  | Tangled vines with snapping flytrap heads. Low damage that poisons, bleeds and ensnares. | Beyond the ice | High |
| Leviathorn  | Enormous plants with flailing tentacles lined with serrated thorns. High damage that bleeds and ensnares. | Beyond the ice | Very high |
| Roastellum  | A tree of orchid-like flowers that spray napalm. Burns. | The desert near the rim | Very high |

# Permits System

AGENT NOTE: How the player uses the permits system. Coming soon.

# Tech

AGENT NOTE: How the player equips and upgrades their party's gear. Coming soon.

# Chat and Co-Op

AGENT NOTE: How chat and multiplayer works. Coming soon.
