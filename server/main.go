package main

import (
	"flag"
	"log"
	"net/http"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

func main() {
	addr := flag.String("addr", "localhost:8080", "address to listen on")
	dbPath := flag.String("db", "world.db", "path to the world's SQLite database")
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

	http.HandleFunc("/ws", func(rw http.ResponseWriter, r *http.Request) {
		serveClient(world, rw, r)
	})
	log.Printf("listening on %s", *addr)
	log.Fatal(http.ListenAndServe(*addr, nil))
}

// serveClient reads commands from one websocket and queues them as events.
func serveClient(world *World, rw http.ResponseWriter, r *http.Request) {
	conn, err := websocket.Accept(rw, r, nil)
	if err != nil {
		log.Printf("accept: %v", err)
		return
	}
	ctx := r.Context()
	c := &Client{send: make(chan []byte, clientSendSize)}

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
			Type string `json:"type"`
			Dir  string `json:"dir"`
		}
		if err := wsjson.Read(ctx, conn, &cmd); err != nil {
			return
		}
		if cmd.Type == "move" {
			world.events <- Event{Kind: EventMove, Client: c, Dir: cmd.Dir}
		}
	}
}
