# ADR-0004: Seeded World Generation and Procedural Room Images

## Decision

* When a world is created, the server picks a random seed and generates every room from it with a seeded PRNG (Go's `math/rand/v2` PCG).
* The seed and every generated room are saved to the world's database once. Later loads read rooms from the database. They're never regenerated from the seed.
* A room's properties stay on the server until the room is cleared. Only then are they sent to clients.
* Room images are compositionally rendered on the client as SVG from the room's properties, then drawn onto the map canvas.

## Rationale

* Saving rooms means room state can change during play without any special handling, and a change to the generator never alters existing worlds.
* The stored seed acts as the world's unique ID for co-op multiplayer and allows for PRNG debugging.
* Keeping unexplored rooms on the server stops players from reading the map ahead of exploring it.
* SVG graphics are lightweight in terms of data size and scale cleanly at every zoom level.
* Compositional rendering reduces the number of image assets the designer needs to produce.
* Images are cached by appearance, so only a few dozen distinct images are ever rasterized.

## Alternatives Considered

* Regenerating rooms from the seed on every load: smaller database, but changed rooms would need a separate overlay of diffs, and generator changes would silently reshape existing worlds.
* Hand-drawn image assets per terrain: richer art, but needs an asset pipeline and serving strategy before deployment decisions are made. Procedural images can be replaced or layered with assets later.
* Sending all room data to the client up front: simpler protocol, but reveals the whole map.
