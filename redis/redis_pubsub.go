package redis

import (
	"context"
	"log/slog"

	"github.com/redis/go-redis/v9"
	"github.com/reugn/go-streams"
)

// PubSubSource represents a Redis Pub/Sub source connector.
//
// In the Publish/Subscribe messaging paradigm senders (publishers)
// are not programmed to send their messages to specific receivers (subscribers).
// Rather, published messages are characterized into channels, without knowledge
// of what (if any) subscribers there may be.
type PubSubSource struct {
	redisClient *redis.Client
	channel     string
	out         chan any

	logger *slog.Logger
}

var _ streams.Source = (*PubSubSource)(nil)

// NewPubSubSource returns a new [PubSubSource] connector.
//
// The given redisClient is subscribed to the provided channel.
// The replies to subscription and unsubscribing operations are sent in the form
// of messages so that the client reads a coherent stream of messages where the
// first element indicates the type of message.
func NewPubSubSource(ctx context.Context, redisClient *redis.Client,
	channel string, logger *slog.Logger) (*PubSubSource, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// wait for a confirmation that subscription is created before
// publishing anything

// asynchronously consume data and send it downstream

func (ps *PubSubSource) process(ctx context.Context, ch <-chan *redis.Message) {
	_ = "STUB: not implemented"
	return
}

// route incoming messages downstream

// Via asynchronously streams data to the given Flow and returns it.
func (ps *PubSubSource) Via(operator streams.Flow) streams.Flow {
	_ = "STUB: not implemented"
	return *new(streams.Flow)
}

// Out returns the output channel of the PubSubSource connector.
func (ps *PubSubSource) Out() <-chan any {
	_ = "STUB: not implemented"

	// PubSubSink represents a Redis Pub/Sub sink connector.
	return nil
}

type PubSubSink struct {
	redisClient *redis.Client
	channel     string
	in          chan any

	done   chan struct{}
	logger *slog.Logger
}

var _ streams.Sink = (*PubSubSink)(nil)

// NewPubSubSink returns a new [PubSubSink] connector.
//
// The incoming messages will be published to the given target channel using
// the provided redis.Client.
func NewPubSubSink(ctx context.Context, redisClient *redis.Client,
	channel string, logger *slog.Logger) *PubSubSink {
	_ = "STUB: not implemented"
	return nil
}

// begin processing upstream data

func (ps *PubSubSink) process(ctx context.Context) {
	_ = "STUB: not implemented"
	// signal data processing completion
	return
}

// In returns the input channel of the PubSubSink connector.
func (ps *PubSubSink) In() chan<- any {
	_ = "STUB: not implemented"

	// AwaitCompletion blocks until the PubSubSink connector has completed
	// processing all the received data.
	return nil
}

func (ps *PubSubSink) AwaitCompletion() { _ = "STUB: not implemented"; return }
