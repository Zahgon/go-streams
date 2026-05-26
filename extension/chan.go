package extension

import (
	"github.com/reugn/go-streams"
)

// ChanSource represents an inbound connector that creates a stream of
// elements from a channel.
type ChanSource struct {
	in chan any
}

var _ streams.Source = (*ChanSource)(nil)

// NewChanSource returns a new ChanSource connector.
func NewChanSource(in chan any) *ChanSource { _ = "STUB: not implemented"; return nil }

// Via asynchronously streams data to the given Flow and returns it.
func (cs *ChanSource) Via(operator streams.Flow) streams.Flow {
	_ = "STUB: not implemented"
	return *new(streams.Flow)
}

// Out returns the output channel of the ChanSource connector.
func (cs *ChanSource) Out() <-chan any {
	_ = "STUB: not implemented"

	// ChanSink represents an outbound connector that writes streaming data
	// to a channel.
	return nil
}

type ChanSink struct {
	Out chan any
}

var _ streams.Sink = (*ChanSink)(nil)

// NewChanSink returns a new ChanSink connector.
func NewChanSink(out chan any) *ChanSink { _ = "STUB: not implemented"; return nil }

// In returns the input channel of the ChanSink connector.
func (ch *ChanSink) In() chan<- any {
	_ = "STUB: not implemented"

	// AwaitCompletion is a no-op for the ChanSink.
	return nil
}

func (ch *ChanSink) AwaitCompletion() {
	_ = "STUB: not implemented"
	// no-op
	return
}
