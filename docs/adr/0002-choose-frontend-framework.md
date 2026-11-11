# ADR-0002: Choose Frontend Ecosystem

## Decision

* Language: TypeScript
* UI framework: Vue 3
* Build tool: Vite
* Map rendering: HTML Canvas
* Styling: CSS

## Rationale

* Vue's template-based approach is straightforward to read and understand.
* Its component model encourages small, self-contained UI elements.
* Reactive data binding keeps the interface synchronized with application state.
* Excellent TypeScript and Vite integration.
* Well suited to an interface-heavy game with a relatively simple tiled map.
* Mature ecosystem and good documentation.
* Provides sufficient functionality without introducing a full game engine.

## Alternatives Considered

* React: Excellent ecosystem and TypeScript support, but JSX and its component model introduce a somewhat steeper learning curve.
* Phaser: A capable 2D game framework with built-in tilemaps, cameras, and input handling. More functionality than currently needed.
* Vanilla TypeScript: Less framework overhead, but requires more manual work to organize and maintain a growing interface.
