package main

import (
	"flag"
	"log"
	"net/http"
	"regexp"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

func main() {
	addr := flag.String("addr", "localhost:8080", "address to listen on")
	dbPath := flag.String("db", "world.db", "path to the world's SQLite database")
	origin := flag.String("origin", "", "host of the page that clients connect from, when a proxy changes the request's host")
	flag.Parse()

	store, err := OpenStore(*dbPath)
	if err != nil {
		log.Fatalf("open store: %v", err)
	}
	world, err := NewWorld(store)
	if err != nil {
		log.Fatalf("load world: %v", err)
	}
	go world.Run()

	// The game websocket is the only thing served, so it answers on every path.
	// A proxy may forward the client's /ws under a different path.
	accept := &websocket.AcceptOptions{}
	if *origin != "" {
		accept.OriginPatterns = []string{*origin}
	}
	http.HandleFunc("/", func(rw http.ResponseWriter, r *http.Request) {
		serveClient(world, accept, rw, r)
	})
	log.Printf("listening on %s", *addr)
	log.Fatal(http.ListenAndServe(*addr, nil))
}

// Each device picks a random UUID and keeps it in localStorage. This is
// identification, not authentication: Google OAuth will replace it.
var playerIDPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// serveClient reads commands from one websocket and queues them as events.
func serveClient(world *World, accept *websocket.AcceptOptions, rw http.ResponseWriter, r *http.Request) {
	playerID := r.URL.Query().Get("player")
	if !playerIDPattern.MatchString(playerID) {
		http.Error(rw, "missing or invalid player id", http.StatusBadRequest)
		return
	}
	conn, err := websocket.Accept(rw, r, accept)
	if err != nil {
		log.Printf("accept: %v", err)
		return
	}
	ctx := r.Context()
	c := &Client{PlayerID: playerID, send: make(chan []byte, clientSendSize)}

	// Writer: forward messages until the game thread closes the channel or the socket fails.
	go func() {
		for msg := range c.send {
			if err := conn.Write(ctx, websocket.MessageText, msg); err != nil {
				break
			}
		}
		conn.CloseNow()
	}()

	world.events <- Event{Kind: EventJoin, Client: c}
	defer func() { world.events <- Event{Kind: EventLeave, Client: c} }()

	for {
		var cmd struct {
			Type    string  `json:"type"`
			Dir     string  `json:"dir"`
			Network Network `json:"network"`
			Name    string  `json:"name"`
			Weapon  string  `json:"weapon"`
			Target  int     `json:"target"`
			X       int     `json:"x"`
			Y       int     `json:"y"`
		}
		if err := wsjson.Read(ctx, conn, &cmd); err != nil {
			return
		}
		switch cmd.Type {
		case "move":
			world.events <- Event{Kind: EventMove, Client: c, Dir: cmd.Dir}
		case "upgrade":
			if _, ok := networkMax[cmd.Network]; ok {
				world.events <- Event{Kind: EventUpgrade, Client: c, Pos: Pos{cmd.X, cmd.Y}, Network: cmd.Network}
			}
		case "collect":
			// Always from the room the player is in, so the server ignores any position sent.
			if isDiscoverable(cmd.Name) {
				world.events <- Event{Kind: EventCollect, Client: c, Name: cmd.Name}
			}
		case "attack":
			// Always in the player's own battle, so the server needs only the weapon and the enemy.
			if _, ok := weapons[cmd.Weapon]; ok {
				world.events <- Event{Kind: EventAttack, Client: c, Name: cmd.Weapon, Target: cmd.Target}
			}
		case "retreat":
			world.events <- Event{Kind: EventRetreat, Client: c}
		}
	}
}
