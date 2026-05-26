package nats

import (
	"context"
	"log/slog"

	stan "github.com/nats-io/stan.go"
	"github.com/reugn/go-streams"
)

// StreamingSource represents a NATS Streaming source connector.
// Deprecated: Use [JetStreamSource] instead.
type StreamingSource struct {
	conn             stan.Conn
	subscriptions    []stan.Subscription
	subscriptionType stan.SubscriptionOption
	topics           []string
	out              chan any

	logger *slog.Logger
}

var _ streams.Source = (*StreamingSource)(nil)

// NewStreamingSource returns a new [StreamingSource] connector.
func NewStreamingSource(ctx context.Context, conn stan.Conn,
	subscriptionType stan.SubscriptionOption,
	topics []string, logger *slog.Logger) *StreamingSource {
	_ = "STUB: not implemented"
	return nil
}

// asynchronously consume data and send it downstream

func (ns *StreamingSource) process(ctx context.Context) {
	_ = "STUB: not implemented"
	// bind all topic subscribers
	return
}

// unbind all topic subscriptions

func (ns *StreamingSource) unsubscribe() { _ = "STUB: not implemented"; return }

// Via asynchronously streams data to the given Flow and returns it.
func (ns *StreamingSource) Via(operator streams.Flow) streams.Flow {
	_ = "STUB: not implemented"
	return *new(streams.Flow)
}

// Out returns the output channel of the StreamingSource connector.
func (ns *StreamingSource) Out() <-chan any {
	_ = "STUB: not implemented"

	// StreamingSink represents a NATS Streaming sink connector.
	// Deprecated: Use [JetStreamSink] instead.
	return nil
}

type StreamingSink struct {
	conn  stan.Conn
	topic string
	in    chan any

	done   chan struct{}
	logger *slog.Logger
}

var _ streams.Sink = (*StreamingSink)(nil)

// NewStreamingSink returns a new [StreamingSink] connector.
func NewStreamingSink(conn stan.Conn, topic string,
	logger *slog.Logger) *StreamingSink {
	_ = "STUB: not implemented"
	return nil
}

// begin processing upstream data

func (ns *StreamingSink) process() {
	_ = "STUB: not implemented"
	// signal data processing completion
	return
}

// In returns the input channel of the StreamingSink connector.
func (ns *StreamingSink) In() chan<- any {
	_ = "STUB: not implemented"

	// AwaitCompletion blocks until the StreamingSink connector has completed
	// processing all the received data.
	return nil
}

func (ns *StreamingSink) AwaitCompletion() { _ = "STUB: not implemented"; return }
