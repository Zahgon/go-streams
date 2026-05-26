package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
	"github.com/reugn/go-streams/flow"
	ws "github.com/reugn/go-streams/websocket"
)

type wsServer struct {
	clients   map[*websocket.Conn]bool
	broadcast chan any
	upgrader  websocket.Upgrader
}

func startWsServer() { _ = "STUB: not implemented"; return }

func (server *wsServer) init() {
	http.HandleFunc("/ws", server.handleConnections)
	go server.handleMessages()

	// send initial message
	go func() {
		<-time.After(time.Second)
		payload := []byte("foo")
		server.broadcast <- ws.Message{
			MsgType: websocket.TextMessage,
			Payload: payload,
		}
	}()

	log.Print("http server started on :8080")
	err := http.ListenAndServe(":8080", nil) //nolint:gosec
	if err != nil {
		log.Fatalf("Error in http.ListAndServe: %s", err)
	}
}

func (server *wsServer) handleConnections(w http.ResponseWriter, r *http.Request) {
	_ = "STUB: not implemented"
	return
}

func (server *wsServer) handleMessages() { _ = "STUB: not implemented"; return }

// close the client and remove it from the list

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	startWsServer()
	time.Sleep(500 * time.Millisecond)

	url := "ws://127.0.0.1:8080/ws"
	source, err := ws.NewSource(ctx, url, nil)
	if err != nil {
		log.Fatal(err)
	}

	mapFlow := flow.NewMap(addAsterisk, 1)

	sink, err := ws.NewSink(url, nil)
	if err != nil {
		log.Fatal(err)
	}

	source.
		Via(mapFlow).
		To(sink)
}

var addAsterisk = func(msg ws.Message) string {
	return string(msg.Payload) + "*"
}
