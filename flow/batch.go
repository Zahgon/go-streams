package flow

import (
	"time"

	"github.com/reugn/go-streams"
)

// Batch processor breaks a stream of elements into batches based on size or timing.
// When the maximum batch size is reached or the batch time is elapsed, and the
// current buffer is not empty, a new batch will be emitted.
// Note: once a batch is sent downstream, the timer will be reset.
// T indicates the incoming element type, and the outgoing element type is []T.
type Batch[T any] struct {
	maxBatchSize int
	timeInterval time.Duration
	in           chan any
	out          chan any
	buffer       []T
}

// Verify Batch satisfies the Flow interface.
var _ streams.Flow = (*Batch[any])(nil)

// NewBatch returns a new Batch operator using the specified maximum batch size and
// the time interval.
// T specifies the incoming element type, and the outgoing element type is []T.
//
// NewBatch will panic if the maxBatchSize argument is not positive.
func NewBatch[T any](maxBatchSize int, timeInterval time.Duration) *Batch[T] {
	_ = "STUB: not implemented"
	return nil
}

// start stream processing

// Via asynchronously streams data to the given Flow and returns it.
func (b *Batch[T]) Via(flow streams.Flow) streams.Flow {
	_ = "STUB: not implemented"
	return *new(streams.Flow)
}

// To streams data to the given Sink and blocks until the Sink has completed
// processing all data.
func (b *Batch[T]) To(sink streams.Sink) { _ = "STUB: not implemented"; return }

// Out returns the output channel of the Batch operator.
func (b *Batch[T]) Out() <-chan any {
	_ = "STUB: not implemented"

	// In returns the input channel of the Batch operator.
	return nil
}

func (b *Batch[T]) In() chan<- any {
	_ = "STUB: not implemented"

	// transmit submits batches of elements to the next Inlet.
	return nil
}

func (b *Batch[T]) transmit(inlet streams.Inlet) { _ = "STUB: not implemented"; return }

// batchStream buffers the incoming stream and emits a batch of elements
// if the maximum batch size reached or the batch times out.
func (b *Batch[T]) batchStream() { _ = "STUB: not implemented"; return }

// dispatch the batch if the maximum batch size has been reached

// reset the ticker

// send the available buffer elements as a new batch, close the
// output channel and return

// timeout; dispatch and reset the buffer

// flush sends the elements in the buffer downstream and resets the buffer.
func (b *Batch[T]) flush() { _ = "STUB: not implemented"; return }
