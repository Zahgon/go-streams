package main

import (
	"os"
	"strings"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/stan.go"
)

func main() {
	args := os.Args[1:]
	if len(args) > 0 {
		streaming()
	} else {
		jetStream()
	}
}

// docker run --rm --name nats-js -p 4222:4222 nats -js
//
//nolint:funlen
func jetStream() { _ = "STUB: not implemented"; return }

// connect to the NATS server

// create JetStreamContext

// check if the stream already exists; if not, create it

// create stream
// for the set of stream configuration options, see:
// https://docs.nats.io/nats-concepts/jetstream/streams#configuration

// exactly-once semantics

// create a new JetStream source connector

// sets deadline for fetch

// create a new JetStream sink connector

// docker run --rm --name nats-streaming -p 4223:4223 -p 8223:8223 nats-streaming -p 4223 -m 8223
func streaming() { _ = "STUB: not implemented"; return }

// This example uses the StartWithLastReceived subscription option
// there are more available at https://docs.nats.io/developing-with-nats-streaming/receiving

var toUpperString = func(msg string) []byte {
	return []byte(strings.ReplaceAll(strings.ToUpper(msg), "\n", ""))
}

var fetchJetMsg = func(msg *nats.Msg) string {
	return string(msg.Data)
}

var fetchStanMsg = func(msg *stan.Msg) string {
	return string(msg.Data)
}
