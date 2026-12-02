# Deployment

The game runs on a single DreamHost Ubuntu server at `spacegoats.app`, alongside other websites. See [ADR-0006](adr/0006-deployment.md) for why it's set up this way.

## Layout on the server

| Path | Contents |
| --- | --- |
| `~/spacegoats/` | A clone of this repository |
| `~/spacegoats/server/server` | Go server binary, built by each deploy |
| `~/spacegoats/data/` | `world.db` and its WAL files (ignored by git) |
| `~/spacegoats.app/` | The site's public web folder. Each deploy copies the built client here |
| `~/.config/systemd/user/spacegoats.service` | Copy of `deploy/spacegoats.service` |

The repository is kept out of the web folder so its source and `.git` aren't public. DreamHost's web server provides HTTPS and serves the web folder. The Go server runs as the SSH user as a systemd user service and listens only on localhost. An `.htaccess` rule in the web folder forwards websocket connections on `/ws` to it.

## Deploying

Push to GitHub, then run from any terminal:

```sh
ssh spacegoats.app bash spacegoats/deploy/deploy.sh
```

The script pulls the latest code, runs the server checks, builds the server and client, copies the client into the web folder, and restarts the game. It stops at the first failure. If a check fails, the site keeps running the previous build.

Each build's client files have unique names, so old ones are left in the web folder rather than deleted. They're small and harmless.

A restart drops every connection for a moment. Clients reconnect and resync on their own. Anything changed since the last save batch is lost.

There are no database migrations yet. If a deploy changes the schema, run `systemctl --user stop spacegoats` on the server and delete the files in `~/spacegoats/data/`, then deploy again. This resets the world.

Server logs are available with `journalctl --user -u spacegoats`.

## One-time server setup

1. **Host the domain in DreamHost's panel** on this server, with `~/spacegoats.app` as its web folder. Turn on the free Let's Encrypt certificate.

2. **Forwarding `/ws` to the game** needs no setup. `client/public/.htaccess` forwards websocket connections on `/ws` to the game, and each deploy publishes it to the web folder along with the client.

   Don't use DreamHost's **Proxy Server** panel feature for this. It uses Apache's plain HTTP proxy, which drops websocket upgrades, and a panel proxy on `/ws` would take precedence over the `.htaccess` rule.

   The forwarded request arrives addressed to `127.0.0.1`, so `-origin spacegoats.app` in `deploy/spacegoats.service` tells the game which page to accept connections from.

3. **Install the build tools.**
   - **Go:** Ubuntu's Go is older than the version in `server/go.mod`, but Go downloads the version it needs if you allow it:
     ```sh
     go env -w GOTOOLCHAIN=auto
     ```
   - **Node:** Ubuntu's Node is too old for Vite. Install a current LTS release, for example from NodeSource (nodesource.com) or with `nvm`.

4. **Clone the repository** as the SSH user:
   ```sh
   git clone https://github.com/jamesweisner/SpaceGoats.git ~/spacegoats
   mkdir ~/spacegoats/data
   ```
   If the repository is private, the server needs read access to it, for example a read-only deploy key added in the repository's GitHub settings.

5. **Install the game service.** User services normally stop when their user logs out. Lingering keeps them running and starts them at boot. This is the only setup step that needs sudo:
   ```sh
   sudo loginctl enable-linger $USER
   mkdir -p ~/.config/systemd/user
   cp ~/spacegoats/deploy/spacegoats.service ~/.config/systemd/user/
   systemctl --user daemon-reload
   systemctl --user enable spacegoats
   ```

6. **SSH config on your machine:** make sure `ssh spacegoats.app` logs in as the SSH user. If your username there differs from your local one, add this to `~/.ssh/config` on your machine:
   ```
   Host spacegoats.app
       User <SSH user>
   ```

7. **First deploy:** run the deploy command above, then check https://spacegoats.app.

Deploys don't update the service file. If you change it, install it again as in step 5.
