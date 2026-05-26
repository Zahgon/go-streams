package websocket

import (
	"context"
	"log/slog"

	ws "github.com/gorilla/websocket"
	"github.com/reugn/go-streams"
)

// Message represents a WebSocket message container.
// Message types are defined in [RFC 6455], section 11.8.
//
// [RFC 6455]: https://www.rfc-editor.org/rfc/rfc6455.html#section-11.8
type Message struct {
	MsgType int
	Payload []byte
}

// Source represents a WebSocket source connector.
type Source struct {
	connection *ws.Conn
	out        chan any

	logger *slog.Logger
}

var _ streams.Source = (*Source)(nil)

// NewSource creates and returns a new [Source] using the default dialer.
func NewSource(ctx context.Context, url string, logger *slog.Logger) (*Source, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// NewSourceWithDialer returns a new [Source] using the provided dialer.
func NewSourceWithDialer(ctx context.Context, url string,
	dialer *ws.Dialer, logger *slog.Logger) (*Source, error) {
	_ = "STUB: not implemented"
	// create a new client connection
	return nil, nil
}

// asynchronously consume data and send it downstream

func (s *Source) process(ctx context.Context) { _ = "STUB: not implemented"; return }

// exit loop on CloseMessage

// Via asynchronously streams data to the given Flow and returns it.
func (s *Source) Via(operator streams.Flow) streams.Flow {
	_ = "STUB: not implemented"
	return *new(streams.Flow)
}

// Out returns the output channel of the Source connector.
func (s *Source) Out() <-chan any {
	_ = "STUB: not implemented"

	// Sink represents a WebSocket sink connector.
	return nil
}

type Sink struct {
	connection *ws.Conn
	in         chan any

	done   chan struct{}
	logger *slog.Logger
}

var _ streams.Sink = (*Sink)(nil)

// NewSink creates and returns a new [Sink] using the default dialer.
func NewSink(url string, logger *slog.Logger) (*Sink, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// NewSinkWithDialer returns a new [Sink] using the provided dialer.
func NewSinkWithDialer(url string, dialer *ws.Dialer, logger *slog.Logger) (*Sink, error) {
	_ = "STUB: not implemented"
	// create a new client connection
	return nil, nil
}

// begin processing upstream data

func (s *Sink) process() {
	_ = "STUB: not implemented"
	// signal data processing completion
	return
}

// In returns the input channel of the Sink connector.
func (s *Sink) In() chan<- any {
	_ = "STUB: not implemented"

	// AwaitCompletion blocks until the Sink connector has completed
	// processing all the received data.
	return nil
}

func (s *Sink) AwaitCompletion() { _ = "STUB: not implemented"; return }
