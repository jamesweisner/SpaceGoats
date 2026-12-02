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

Entering a room clears it (see `isClear` in [Rooms](engine-architecture.md#rooms)). Cleared rooms belong to the world, so a room cleared by any player is clear for everyone in that co-op world.

## Zoom

Scrolling the mouse wheel or pinching with two fingers zooms the Map View. The view is always an odd number of rooms across, from 5×5 (zoomed in) to the world's width plus a one-room border on each side (53×53 for a 51×51 world), which shows the whole map.

The camera keeps the avatar centered, except near the world's edge, where it stops at the one-room border so the view isn't mostly empty space.

# City Management

AGENT NOTE: How the player interacts with the city. Coming soon.

## Discoverables

Discoverables are items scattered across the map for players to find while exploring: plant samples and technology debris. The kinds of each are listed in `discoverables` in `server/discoverables.go`. Each world holds the same number of copies of every kind, placed in random rooms outside the center when the world is generated; a room may hold several.

A player collects a discoverable in the room they are in with the Collect button in the [Room View](user-interface.md#room-view). Collecting is instant, removes it from the room for everyone, and adds one to the world's count for that kind. Counts belong to the co-op world, not to a player. Every discoverable collected will count towards unlocking things; for now the game only tracks the counts, shown in the [City View](user-interface.md#city-view).

# Battle Mechanics

AGENT NOTE: How the player engages in combat with alien plants. Coming soon.

# Permits System

AGENT NOTE: How the player uses the permits system. Coming soon.

# Tech

AGENT NOTE: How the player equips and upgrades their party's gear. Coming soon.

# Chat and Co-Op

AGENT NOTE: How chat and multiplayer works. Coming soon.
