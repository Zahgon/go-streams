package flow

import (
	"github.com/reugn/go-streams"
)

// PassThrough retransmits incoming elements downstream as they are.
//
// in  -- 1 -- 2 ---- 3 -- 4 ------ 5 --
//
// out -- 1 -- 2 ---- 3 -- 4 ------ 5 --
type PassThrough struct {
	in  chan any
	out chan any
}

// Verify PassThrough satisfies the Flow interface.
var _ streams.Flow = (*PassThrough)(nil)

// NewPassThrough returns a new PassThrough operator.
func NewPassThrough() *PassThrough { _ = "STUB: not implemented"; return nil }

// start processing stream elements

// Via asynchronously streams data to the given Flow and returns it.
func (pt *PassThrough) Via(flow streams.Flow) streams.Flow {
	_ = "STUB: not implemented"
	return *new(streams.Flow)
}

// To streams data to the given Sink and blocks until the Sink has completed
// processing all data.
func (pt *PassThrough) To(sink streams.Sink) { _ = "STUB: not implemented"; return }

// Out returns the output channel of the PassThrough operator.
func (pt *PassThrough) Out() <-chan any {
	_ = "STUB: not implemented"

	// In returns the input channel of the PassThrough operator.
	return nil
}

func (pt *PassThrough) In() chan<- any { _ = "STUB: not implemented"; return nil }

func (pt *PassThrough) transmit(inlet streams.Inlet) { _ = "STUB: not implemented"; return }

func (pt *PassThrough) stream() { _ = "STUB: not implemented"; return }
