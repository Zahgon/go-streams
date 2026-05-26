package kafka

import (
	"context"
	"log/slog"

	"github.com/IBM/sarama"
	"github.com/reugn/go-streams"
)

// SaramaSource represents an Apache Kafka source connector.
type SaramaSource struct {
	consumer sarama.ConsumerGroup
	handler  sarama.ConsumerGroupHandler
	topics   []string
	out      chan any

	logger *slog.Logger
}

var _ streams.Source = (*SaramaSource)(nil)

// NewSaramaSource returns a new [SaramaSource] connector.
func NewSaramaSource(ctx context.Context, consumerGroup sarama.ConsumerGroup,
	topics []string, logger *slog.Logger) *SaramaSource {
	_ = "STUB: not implemented"
	return nil
}

// asynchronously consume messages and send them downstream

func (ks *SaramaSource) process(ctx context.Context) { _ = "STUB: not implemented"; return }

// Consume is called inside an infinite loop, so that when a
// server-side rebalance happens, the consumer session will be
// recreated to get the new claims.

// Via asynchronously streams data to the given Flow and returns it.
func (ks *SaramaSource) Via(operator streams.Flow) streams.Flow {
	_ = "STUB: not implemented"
	return *new(streams.Flow)
}

// Out returns the output channel of the KafkaSource connector.
func (ks *SaramaSource) Out() <-chan any {
	_ = "STUB: not implemented"

	// groupHandler implements the [sarama.ConsumerGroupHandler] interface.
	// ConsumerGroupHandler instances are used to handle individual topic/partition claims.
	// It also provides hooks for the consumer group session life-cycle and
	// allows for triggering logic before or after the consume loop(s).
	return nil
}

type groupHandler struct {
	ready  chan struct{}
	out    chan any
	logger *slog.Logger
}

// Setup is run at the beginning of a new session, before ConsumeClaim.
func (handler *groupHandler) Setup(sarama.ConsumerGroupSession) error {
	_ = "STUB: not implemented"
	// mark the consumer as ready
	return nil
}

// Cleanup is run at the end of a session, once all ConsumeClaim goroutines have exited.
func (handler *groupHandler) Cleanup(sarama.ConsumerGroupSession) error {
	_ = "STUB: not implemented"

	// ConsumeClaim must start a consumer loop of ConsumerGroupClaim's Messages().
	return nil
}

func (handler *groupHandler) ConsumeClaim(session sarama.ConsumerGroupSession,
	claim sarama.ConsumerGroupClaim) error {
	_ = "STUB: not implemented"
	return nil
}

// mark the message as consumed

// SaramaSink represents an Apache Kafka sink connector.
type SaramaSink struct {
	producer sarama.SyncProducer
	topic    string
	in       chan any

	done   chan struct{}
	logger *slog.Logger
}

var _ streams.Sink = (*SaramaSink)(nil)

// NewSaramaSink returns a new [SaramaSink] connector.
func NewSaramaSink(syncProducer sarama.SyncProducer, topic string,
	logger *slog.Logger) *SaramaSink {
	_ = "STUB: not implemented"
	return nil
}

// begin processing upstream records

func (ks *SaramaSink) process() {
	_ = "STUB: not implemented"
	// signal data processing completion
	return
}

// In returns the input channel of the SaramaSink connector.
func (ks *SaramaSink) In() chan<- any {
	_ = "STUB: not implemented"

	// AwaitCompletion blocks until the SaramaSink connector has completed
	// processing all the received data.
	return nil
}

func (ks *SaramaSink) AwaitCompletion() { _ = "STUB: not implemented"; return }
