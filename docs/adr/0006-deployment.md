# ADR-0006: Deployment

## Decision

* The game runs on a DreamHost Ubuntu server that already hosts other websites.
* DreamHost's web hosting serves `spacegoats.app`. It provides the HTTPS certificate (Let's Encrypt, managed in DreamHost's panel) and serves the built client from the site's web folder, `~/spacegoats.app`.
* The server holds a clone of the repository in `~/spacegoats`, outside the web folder. To deploy, the developer pushes to GitHub, then runs `deploy/deploy.sh` on the server over SSH. The script pulls, runs the server checks, builds the server and client, copies the client into the web folder, and restarts the game.
* The Go server runs as a systemd user service owned by the SSH user and listens only on localhost. An `.htaccess` rule, published with the client, has Apache forward websocket connections on `/ws` to it.
* GitHub holds no credentials for the server. The server only reads the repository from it.

## Rationale

* The server's existing web server already uses ports 80 and 443, so the game shares it rather than running a second one.
* DreamHost already manages HTTPS for the other sites, so the game uses the same setup.
* Deploying is one command, and nothing has to be copied between machines. That avoids differences between Windows and Linux tools on the developer's machine.
* Keeping the repository outside the web folder keeps the source and `.git` private.
* Giving a hosted service such as GitHub Actions SSH access to the server would hand a third party credentials for a machine that also hosts other sites.
* A deploy restarts the server, which drops every player's connection and may require a database reset. Deploying by hand keeps that under the developer's control.
* A user service avoids sudoers rules. The only root setup is a one-time `loginctl enable-linger`, which keeps the service running when the user isn't logged in.
* The client already reconnects and resyncs, so a restart only causes a brief disconnect.

## Alternatives Considered

* DreamHost's Proxy Server panel feature: easy to set up, but it uses Apache's plain HTTP proxy, which drops websocket upgrades.
* Caddy as a separate web server: automatic HTTPS with little configuration, but it can't share ports 80 and 443 with the existing web server.
* Building on the developer's machine and copying the build to the server: the server wouldn't need Go and Node, but copying from Windows needs tools Git Bash lacks (`rsync`) or extra steps for permissions and replacing a running binary.
* Deploying from GitHub Actions: deploys are repeatable and logged, but GitHub would hold a private key with shell access to the server.
* Docker images and a registry: more infrastructure than a single binary needs.
* A platform host (Fly.io, Render): less server administration, but the project already has a server.
