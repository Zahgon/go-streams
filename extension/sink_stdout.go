package extension

import (
	"github.com/reugn/go-streams"
)

// StdoutSink represents a simple outbound connector that writes
// streaming data to standard output.
type StdoutSink struct {
	in   chan any
	done chan struct{}
}

var _ streams.Sink = (*StdoutSink)(nil)

// NewStdoutSink returns a new StdoutSink connector.
func NewStdoutSink() *StdoutSink { _ = "STUB: not implemented"; return nil }

// asynchronously process stream data

func (stdout *StdoutSink) process() { _ = "STUB: not implemented"; return }

// In returns the input channel of the StdoutSink connector.
func (stdout *StdoutSink) In() chan<- any {
	_ = "STUB: not implemented"

	// AwaitCompletion blocks until the StdoutSink has processed all received data.
	return nil
}

func (stdout *StdoutSink) AwaitCompletion() { _ = "STUB: not implemented"; return }
