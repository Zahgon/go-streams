package pulsar

import (
	"context"
	"log/slog"

	"github.com/apache/pulsar-client-go/pulsar"
	"github.com/reugn/go-streams"
)

// Source represents an Apache Pulsar source connector.
type Source struct {
	client   pulsar.Client
	consumer pulsar.Consumer
	out      chan any

	logger *slog.Logger
}

var _ streams.Source = (*Source)(nil)

// NewSource returns a new [Source] connector.
func NewSource(ctx context.Context, clientOptions *pulsar.ClientOptions,
	consumerOptions *pulsar.ConsumerOptions, logger *slog.Logger) (*Source, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// asynchronously consume data and send it downstream

func (ps *Source) process(ctx context.Context) { _ = "STUB: not implemented"; return }

// this call blocks until a message is available

// Via asynchronously streams data to the given Flow and returns it.
func (ps *Source) Via(operator streams.Flow) streams.Flow {
	_ = "STUB: not implemented"
	return *new(streams.Flow)
}

// Out returns the output channel of the Source connector.
func (ps *Source) Out() <-chan any {
	_ = "STUB: not implemented"

	// Sink represents an Apache Pulsar sink connector.
	return nil
}

type Sink struct {
	client   pulsar.Client
	producer pulsar.Producer
	in       chan any

	done   chan struct{}
	logger *slog.Logger
}

var _ streams.Sink = (*Sink)(nil)

// NewSink returns a new [Sink] connector.
func NewSink(ctx context.Context, clientOptions *pulsar.ClientOptions,
	producerOptions *pulsar.ProducerOptions, logger *slog.Logger) (*Sink, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// begin processing upstream data

func (ps *Sink) process(ctx context.Context) {
	_ = "STUB: not implemented"
	// signal data processing completion
	return
}

// In returns the input channel of the Sink connector.
func (ps *Sink) In() chan<- any {
	_ = "STUB: not implemented"

	// AwaitCompletion blocks until the Sink connector has completed
	// processing all the received data.
	return nil
}

func (ps *Sink) AwaitCompletion() { _ = "STUB: not implemented"; return }
