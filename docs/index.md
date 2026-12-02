# Space Goats Documentation

<!-- AGENT NOTE:
	* Leave existing headings and text inside comments unchanged.
	* Aim for a 2,000 word ceiling per files in these docs.
-->

<!-- AGENT NOTE: Leave this section unchanged. -->

Space Goats is a web-based co-op multiplayer game for mobile and desktop.
It's about managing and expanding a space habitat built by goats, for goats. But you're just a human.
This game is vegan! You battle alien plants as your habitat expands into theirs.
Space goats has elements of a real time strategy game, city builder, roguelike, and role playing game.
Because part of the audience is mobile, it's safe and easy to put the game down at any time.

## Development Ecosystem

<!-- AGENT NOTE: This section describes choice of languages, frameworks, tools, build, test, and deployment. -->

The game server is written in Go and talks to clients over websockets.
Clients oAuth with google before entering the game.
The client is written in TypeScript using Vue 3 and built using Vite.

Server tests use Go's standard `testing` package. The client's only automated check is the TypeScript type-check ([ADR-0005](adr/0005-testing-approach.md)).
Deploys run on a single DreamHost Ubuntu server, which pulls the code from GitHub and builds it in place with `deploy/deploy.sh`. DreamHost's web hosting provides HTTPS and serves the client, and a systemd user service runs the game server ([ADR-0006](adr/0006-deployment.md)).
See `deployment.md` for the deploy process and one-time server setup.

## Gameplay

<!-- AGENT NOTE: This section describes UX flows, game mechanics, and outcomes from the player's perspective. -->

This is a summary breakdown of player experience workflows.

See `gameplay.md` for more details on these workflow.

<!-- AGENT NOTE: Maintain links from this section to gameplay.md -->

- Login: Using oAuth to authenticate via Google.
- New World: Crating a new game world.
- Onboarding: Game hints for new players.
- Map Movement: How the player interacts with the world map.
- City Management: How the player interacts with the city.
- Battle Mechanics: How the player engages in combat with alien plants.
- Permits System: How the player uses the permits system.
- Tech: How the player eqips and upgrades their party's gear.
- Chat and Co-Op: How chat and multiplayer works.

## User Interface

<!-- AGENT NOTE: This section describes what the users sees. -->

This is a summary of different UI pages and views.

See `user-interface.md` for more details on these components.

<!-- AGENT NOTE: Maintain links from this section to user-interface.md -->

- Login Page
- Worlds Page
- Game Page
	- Map View
	- Room View
	- Battle View
	- City View
	- Permits View
	- Tech View
	- Chat View
- Rarity Colors

## Engine Architecture

<!-- AGENT NOTE: This section describes implementation details on the back end. -->

See `engine-architecture.md` for more details on each system.

<!-- AGENT NOTE: Maintain links from this section to engine-architecture.md -->

AGENT TODO: Please fill this out from engine-architecture.md
