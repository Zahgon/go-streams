package flow

import (
	"github.com/reugn/go-streams"
)

// FlatMapFunction represents a FlatMap transformation function.
type FlatMapFunction[T, R any] func(T) []R

// FlatMap takes one element and produces zero, one, or more elements.
//
// in  -- 1 -- 2 ---- 3 -- 4 ------ 5 --
//
// [ -------- FlatMapFunction -------- ]
//
// out -- 1' - 2' -------- 4'- 4" - 5' -
type FlatMap[T, R any] struct {
	flatMapFunction FlatMapFunction[T, R]
	in              chan any
	out             chan any
	parallelism     int
}

// Verify FlatMap satisfies the Flow interface.
var _ streams.Flow = (*FlatMap[any, any])(nil)

// NewFlatMap returns a new FlatMap operator.
// T specifies the incoming element type, and the outgoing element type is []R.
//
// flatMapFunction is the FlatMap transformation function.
// parallelism specifies the number of goroutines to use for parallel processing. If
// the order of elements in the output stream must be preserved, set parallelism to 1.
//
// NewFlatMap will panic if parallelism is less than 1.
func NewFlatMap[T, R any](flatMapFunction FlatMapFunction[T, R], parallelism int) *FlatMap[T, R] {
	_ = "STUB: not implemented"
	return nil
}

// start processing stream elements

// Via asynchronously streams data to the given Flow and returns it.
func (fm *FlatMap[T, R]) Via(flow streams.Flow) streams.Flow {
	_ = "STUB: not implemented"
	return *new(streams.Flow)
}

// To streams data to the given Sink and blocks until the Sink has completed
// processing all data.
func (fm *FlatMap[T, R]) To(sink streams.Sink) { _ = "STUB: not implemented"; return }

// Out returns the output channel of the FlatMap operator.
func (fm *FlatMap[T, R]) Out() <-chan any {
	_ = "STUB: not implemented"

	// In returns the input channel of the FlatMap operator.
	return nil
}

func (fm *FlatMap[T, R]) In() chan<- any { _ = "STUB: not implemented"; return nil }

func (fm *FlatMap[T, R]) transmit(inlet streams.Inlet) { _ = "STUB: not implemented"; return }

// stream reads elements from the input channel, applies the flatMapFunction
// to each element, and sends the resulting elements to the output channel.
// It uses a pool of goroutines to process elements in parallel.
func (fm *FlatMap[T, R]) stream() { _ = "STUB: not implemented"; return }

// create a pool of worker goroutines

// wait for worker goroutines to finish processing inbound elements

// close the output channel
