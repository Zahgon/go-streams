package extension

import "github.com/reugn/go-streams"

// IgnoreSink represents a simple outbound connector that discards
// all elements of a stream.
type IgnoreSink struct {
	in chan any
}

var _ streams.Sink = (*IgnoreSink)(nil)

// NewIgnoreSink returns a new IgnoreSink connector.
func NewIgnoreSink() *IgnoreSink { _ = "STUB: not implemented"; return nil }

// asynchronously process stream data

func (ignore *IgnoreSink) process() { _ = "STUB: not implemented"; return }

// In returns the input channel of the IgnoreSink connector.
func (ignore *IgnoreSink) In() chan<- any {
	_ = "STUB: not implemented"

	// AwaitCompletion is a no-op for the IgnoreSink.
	return nil
}

func (ignore *IgnoreSink) AwaitCompletion() {
	_ = "STUB: not implemented"
	// no-op
	return
}
