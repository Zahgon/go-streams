package main

import (
	"time"

	ext "github.com/reugn/go-streams/extension"
	"github.com/reugn/go-streams/flow"
)

type message struct {
	msg string
}

func (msg *message) String() string { _ = "STUB: not implemented"; return "" }

func main() {
	source := ext.NewChanSource(tickerChan(time.Second))
	mapFlow := flow.NewMap(quote, 1)
	sink := ext.NewStdoutSink()

	source.
		Via(mapFlow).
		To(sink)
}

func quote(msg *message) *message { _ = "STUB: not implemented"; return nil }

func tickerChan(interval time.Duration) chan any { _ = "STUB: not implemented"; return nil }
