package nats

import (
	"context"
	"log/slog"

	"github.com/nats-io/nats.go"
	"github.com/reugn/go-streams"
)

// JetStreamSourceConfig specifies parameters for the JetStream source connector.
// Use NewJetStreamSourceConfig to create a new JetStreamSourceConfig with default values.
type JetStreamSourceConfig struct {
	Conn           *nats.Conn
	JetStreamCtx   nats.JetStreamContext
	Subject        string
	ConsumerName   string         // For an ephemeral pull consumer use an empty string.
	FetchBatchSize int            // FetchBatchSize is used by the pull consumer.
	Ack            bool           // Ack determines whether to acknowledge delivered messages by the consumer.
	SubOpts        []nats.SubOpt  // SubOpt configures options for subscribing to JetStream consumers.
	PullOpts       []nats.PullOpt // PullOpt are the options that can be passed when pulling a batch of messages.
	AckOpts        []nats.AckOpt  // AckOpt are the options that can be passed when acknowledge a message.
}

// validate validates the JetStream source configuration values.
func (config *JetStreamSourceConfig) validate() error { _ = "STUB: not implemented"; return nil }

// NewJetStreamSourceConfig returns a new [JetStreamSourceConfig] with default values.
func NewJetStreamSourceConfig(conn *nats.Conn, jetStreamContext nats.JetStreamContext,
	subject string) *JetStreamSourceConfig {
	_ = "STUB: not implemented"
	return nil
}

// JetStreamSource represents a NATS JetStream source connector.
type JetStreamSource struct {
	config       *JetStreamSourceConfig
	subscription *nats.Subscription
	out          chan any

	logger *slog.Logger
}

var _ streams.Source = (*JetStreamSource)(nil)

// NewJetStreamSource returns a new [JetStreamSource] connector.
// A pull-based subscription is used to consume data from the subject.
func NewJetStreamSource(ctx context.Context, config *JetStreamSourceConfig,
	logger *slog.Logger) (*JetStreamSource, error) {
	_ = "STUB: not implemented"
	// create a pull based consumer
	return nil, nil
}

// asynchronously consume data and send it downstream

func (js *JetStreamSource) process(ctx context.Context) { _ = "STUB: not implemented"; return }

// pull a batch of messages from the stream

// send the message downstream

// acknowledge the message

// reset the redelivery timer on the server

// Via asynchronously streams data to the given Flow and returns it.
func (js *JetStreamSource) Via(operator streams.Flow) streams.Flow {
	_ = "STUB: not implemented"
	return *new(streams.Flow)
}

// Out returns the output channel of the JetStreamSource connector.
func (js *JetStreamSource) Out() <-chan any {
	_ = "STUB: not implemented"

	// JetStreamSinkConfig specifies parameters for the JetStream sink connector.
	return nil
}

type JetStreamSinkConfig struct {
	Conn         *nats.Conn
	JetStreamCtx nats.JetStreamContext
	Subject      string
	DrainConn    bool          // Determines whether to drain the connection when the upstream is closed.
	PubOpts      []nats.PubOpt // PubOpt configures options for publishing JetStream messages.
}

// validate validates the JetStream sink configuration values.
func (config *JetStreamSinkConfig) validate() error { _ = "STUB: not implemented"; return nil }

// JetStreamSink represents a NATS JetStream sink connector.
type JetStreamSink struct {
	config *JetStreamSinkConfig
	in     chan any

	done   chan struct{}
	logger *slog.Logger
}

var _ streams.Sink = (*JetStreamSink)(nil)

// NewJetStreamSink returns a new [JetStreamSink] connector.
// The stream for the configured subject is expected to exist.
func NewJetStreamSink(config *JetStreamSinkConfig,
	logger *slog.Logger) (*JetStreamSink, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// begin processing upstream data

func (js *JetStreamSink) process() {
	_ = "STUB: not implemented"
	// signal data processing completion
	return
}

// puts all subscriptions into a drain state

// In returns the input channel of the JetStreamSink connector.
func (js *JetStreamSink) In() chan<- any {
	_ = "STUB: not implemented"

	// AwaitCompletion blocks until the JetStreamSink connector has completed
	// processing all the received data.
	return nil
}

func (js *JetStreamSink) AwaitCompletion() { _ = "STUB: not implemented"; return }
