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

The top half of the Game Page is the Map View which is a 2D grid of rooms. Rooms are depicted as a square image representing the contents and status of the room. The player can move N/S/E/W and the focus tracks with the avatar at the center, and can zoom between 5×5 rooms and the whole map. The avatar is indicated by a dot with box corner reticles around it in a bright color like orange. Other online players appear as light dots. Cleared rooms show a generated top-down terrain image: pale blue ice with cracks, green grass with tufts, or tan desert with wind ripples, shaded by temperature within each terrain. When the room's ore abundance is Epic or Legendary, a small pickaxe in the image's top-right corner shows it using the [rarity colors](#rarity-colors); Common and Rare ore is not marked. Rooms with roads show narrow roads from the center toward each neighbor that also has roads (a line, an L, a T or a cross), in the road level's [color](#room-view), or a dot when no neighbor has roads yet. Rooms with power show a lightning bolt in the image's top-left corner, the same size as the pickaxe, with a thin border a few shades darker than its fill: yellow for low voltage, orange for high voltage. Thin, gently S-shaped power lines in the border color run from the bolt toward each neighbor that also has power, meeting the neighbor's line at the shared edge. Rooms without power show neither. A small grey legend in the upper left corner reads "Use WASD to move", or "Swipe to move" on touch devices. See [Map Movement](gameplay.md#map-movement) for keyboard and touch controls. The player can pan to see other parts of the map (two-finger drag on touch, left-click drag on desktop); when they next move, the view glides back to center on their avatar over 0.25 seconds. On desktop the map grows to fill the whole window. On touch devices the page itself cannot be zoomed, so pinching only zooms the map. Only rooms that have been previously entered/discovered are shown in detail, the rest are depicted as empty dotted-outline boxes indicating they have not yet been explored.

When the player attempts to move into a room with enemies, the Battle View appears. Fighting only happens if they choose violence. Otherwise they can close the Battle View and return to the Room View. If the battle is fought and won, the player finally moves into the desired room.

### Room View

Below the map is the Room View which shows the contents and properties of the selected room, ususally the one the player is visiting. 

- The player and any party members
- Summary of enemies if present at the N/S/E/W exits
- Obtainable objects in the room with buttons to pick them up
- Terrain summary which can expand for more details
- Buildings summary which can expand into an interactable build manager

For now the Room View always shows the room the player is in; selecting other rooms comes later. It is built so far from two sections, each a list of line items with a 32px icon, a label and a value:

- **Terrain**
  - Temperature: the room's map terrain image (without the ore marker, roads or power), then the temperature in °F and the terrain name.
  - Ore: the map's pickaxe in the ore's [rarity color](#rarity-colors) (shown for every tier here, unlike on the map), then abundance in parts per million (abundance 0–1 shown as 0–1,000 PPM) and the rarity name.
- **Buildings**
  - Roads: an icon and name for the room's road quality, colored by level, and an Upgrade button.
  - Power: the map's lightning bolt in the level's color (the dotted empty box when disconnected) and the level's name, and an Upgrade button.

| Roads | Name                 | Icon                                    | Color     |
|-------|----------------------|-----------------------------------------|-----------|
| 0     | No Roads             | Dotted empty box, like unexplored rooms | `#555`    |
| 1     | Primitive Paths      | Winding dotted trail                    | Common    |
| 2     | Paved Roads          | Two edges and a dashed center line      | Rare      |
| 3     | Shipping Railways    | Two rails on ties                       | Epic      |
| 4     | Maglev Superhighways | Enclosed guideway with chevrons         | Legendary |

| Power | Name         | Icon                                    | Color             |
|-------|--------------|-----------------------------------------|-------------------|
| 0     | No Power     | Dotted empty box, like unexplored rooms | `#555`            |
| 1     | Low Voltage  | Lightning bolt                          | Yellow `#FFD84A`  |
| 2     | High Voltage | Lightning bolt                          | Orange `#FF9A2E`  |

Upgrade asks the server to start a construction job that raises the roads or power by one level; roads and power can be built at the same time. While a job runs, the button reads "Under construction..." and is disabled, and a progress bar fills the button's background from left to right over the job's duration. Every connected player sees the same state, and the bar picks up where the job actually is for a player who connects or refreshes mid-construction. Outside the center room, a network may not exceed the best level of that network in the four adjacent rooms. When that blocks an upgrade, the button is disabled and reads "No adjacent roads" (or power) if no adjacent room has any, or "Upgrade adjacent roads first" (or power) otherwise. Upgrade buttons are right-justified so they line up with one another, and every label reserves its space so the button's width doesn't change. The button is hidden at the top level: Maglev Superhighways or High Voltage.

- **Discoverables** (below Buildings)
  - One line per [discoverable](gameplay.md#discoverables) in the room: a green sprig icon for plant samples or a broken grey cog for technology debris, its name, and a Collect button that collects it immediately. Duplicates get a line each. With none left, the section reads "Nothing left to discover here".

Buildings and Discoverables share one set of columns, so every Upgrade and Collect button is the same width.

The player must remove enemies from an adjacent room before entering a room, so the Room View only appears for rooms that have been cleared and explored. If the player selects an unexplored room, the Room View shows up blank except for a background image that visually communicates the room has not been explored and "here be monsters".

### Battle View

The Battle View opens as a modal dialog when the player tries to move into a room with enemies (see [Battle Mechanics](gameplay.md#battle-mechanics)). It is split down the middle: the room's enemies on the left, and every player in the battle on the right. It updates live as anyone in the battle attacks.

The player picks a target by tapping an enemy's card (the first enemy is picked to start with), then attacks it with one of the weapon buttons along the bottom: Flamethrower, Laser Sickle or Weed Eater. Closing the dialog with its ✕ button, the Escape key or a click outside it is a retreat: the player leaves the battle. It closes by itself when the battle is won or the player is knocked out. The player can't move while it is open.

Each combatant is shown as a **Battle Card**:

- **Portrait**: for now, a placeholder silhouette of a body in a T-pose.
- **Title**: the player's name or the enemy's class, then its level in parentheses. Until players have names, a player is "Player" and the first four characters of their id.
- **HP bar**: fills red in proportion to current HP, labeled current HP / max HP.
- **Status bar**: a row of status icons, one for each status effect with at least one stacked.

A **status icon** is a filled shape tinted green for a buff or red for a nerf, with how many are stacked as a digit in its bottom-right corner (defined in `client/src/statuses.ts`).

| Status  | Kind | Shape          |
|---------|------|----------------|
| Poison  | Nerf | Skull          |
| Burn    | Nerf | Flame          |
| Bleed   | Nerf | Teardrop       |
| Ensnare | Nerf | Spider web     |
| Venom   | Buff | Skull          |
| Aflame  | Buff | Flame          |
| Sharp   | Buff | Star           |
| Charge  | Buff | Lightning bolt |

### City View

A City button at the end of the status line opens the City View as a modal dialog. It closes with its ✕ button, the Escape key, or a click outside it.

For now it shows the world's [discoverables](gameplay.md#discoverables): a total found out of all copies in the world, then a table each for plant samples and technology debris listing every kind with its icon, how many have been found, and how many remain undiscovered. Below them, a Biological samples table lists every enemy class with how many samples the city holds: one per enemy defeated. It updates live as any player collects or defeats an enemy.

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
