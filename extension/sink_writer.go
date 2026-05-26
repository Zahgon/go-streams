package extension

import (
	"io"

	"github.com/reugn/go-streams"
)

// WriterSink represents an outbound connector that writes data to an io.WriteCloser.
// It consumes messages from its input channel, converts them to byte slices,
// and writes them to the configured writer.
type WriterSink struct {
	writer io.WriteCloser
	in     chan any
	done   chan struct{}

	opts options
}

var _ streams.Sink = (*WriterSink)(nil)

// NewWriterSink returns a new WriterSink connector.
// It takes an io.WriteCloser, and optional configuration options.
func NewWriterSink(writer io.WriteCloser, opts ...Opt) (*WriterSink, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// apply functional options to configure the sink

// asynchronously process stream data

// process reads messages from the input channel, converts them to byte slices,
// and writes them to the writer.
func (s *WriterSink) process() { _ = "STUB: not implemented"; return }

// Write the received bytes to the writer. Use the specified
// retry function to retry if an error occurs.
// If failed to write, cancel the source context, drain the input
// channel and terminate the stream processing.

// cancel the source context

// discard buffered input elements

// In returns the input channel of the WriterSink connector.
func (s *WriterSink) In() chan<- any {
	_ = "STUB: not implemented"

	// AwaitCompletion blocks until the WriterSink has processed all received data,
	// closed the connection, and released all resources.
	return nil
}

func (s *WriterSink) AwaitCompletion() { _ = "STUB: not implemented"; return }
