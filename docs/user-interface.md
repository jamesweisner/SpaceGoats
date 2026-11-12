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

The top half of the Game Page is the Map View which is a 2D grid of rooms. Rooms are depicted as a square image representing the contents and status of the room. The player can move N/S/E/W and the focus tracks with the avatar at the center, and can zoom between 5×5 rooms and the whole map. The avatar is indicated by a dot with box corner reticles around it in a bright color like orange. Other online players appear as light dots. Cleared rooms are filled a grassy green. A small grey legend in the upper left corner reads "Use WASD to move", or "Swipe to move" on touch devices. See [Map Movement](gameplay.md#map-movement) for keyboard and touch controls. The player can pan to see other parts of the map and later return focus to their avatar. Only rooms that have been previously entered/discovered are shown in detail, the rest are depicted as empty dotted-outline boxes indicating they have not yet been explored.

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
