# User Interface

## Login Page

Unauthenticated users see a login page with a button to log in via Google oAuth.

## Worlds Page

Once authenticated, users see a list of worlds they can join.
This is one big list comprised of three secitons.

1. The player's own worlds
2. Friend's co-op worlds
3. A button to greate a new world

The player can remove these bookmarks to friend's worlds and re-add them using a co-op URL.

## Game Page

### Map View

The top half of the Game Page is the Map View which is a 2D grid of rooms. Rooms are depicted as a square image representing the contents and status of the room. The player can move N/S/E/W and the focus tracks with the avatar at the center, and can zoom between 5×5 rooms and the whole map. The avatar is indicated by a dot with box corner reticles around it in a bright color like orange. Other online players appear as light dots. Cleared rooms show a generated top-down terrain image: pale blue ice with cracks, green grass with tufts, or tan desert with wind ripples, shaded by temperature within each terrain. When the room's ore abundance is Epic or Legendary, a small pickaxe in the image's top-right corner shows it using the [rarity colors](#rarity-colors); Common and Rare ore is not marked. A small grey legend in the upper left corner reads "Use WASD to move", or "Swipe to move" on touch devices. See [Map Movement](gameplay.md#map-movement) for keyboard and touch controls. The player can pan to see other parts of the map (two-finger drag on touch, left-click drag on desktop); when they next move, the view glides back to center on their avatar over 0.25 seconds. On desktop the map grows to fill the whole window. On touch devices the page itself cannot be zoomed, so pinching only zooms the map. Only rooms that have been previously entered/discovered are shown in detail, the rest are depicted as empty dotted-outline boxes indicating they have not yet been explored.

When the player attempts to move into a room with enemies, the Battle View appears. Fighting only happens if they choose violence. Otherwise they can close the Battle View and return to the Room View. If the battle is fought and won, the player finally moves into the desired room.

### Room View

Below the map is the Room View which shows the contents and properties of the selected room, ususally the one the player is visiting. 

- The player and any party members
- Summary of enemies if present at the N/S/E/W exits
- Obtainable objects in the room with buttons to pick them up
- Terrain summary which can expand for more details
- Buildings summary which can expand into an interactable build manager

The player must remove enemies from an adjacent room before entering a room, so the Room View only appears for rooms that have been cleared and explored. If the player selects an unexplored room, the Room View shows up blank except for a background image that visually communicates the room has not been explored and "here be monsters".

### Battle View

AGENT NOTE: Coming soon.

### City View

AGENT NOTE: Coming soon.

### Permits View

AGENT NOTE: Coming soon.

### Tech View

AGENT NOTE: Coming soon.

### Chat View

AGENT NOTE: Coming soon.

## Rarity Colors

Any value from 0 to 1 that represents quality or abundance maps to one of four evenly spaced rarity tiers. Use these colors wherever rarity is shown (defined in `client/src/rarity.ts`).

| Tier      | Range     | Color     |
|-----------|-----------|-----------|
| Common    | 0–0.25    | `#FFFFFF` |
| Rare      | 0.25–0.5  | `#0070DD` |
| Epic      | 0.5–0.75  | `#A335EE` |
| Legendary | 0.75–1    | `#FF8000` |
