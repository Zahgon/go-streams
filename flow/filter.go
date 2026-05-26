package flow

import (
	"github.com/reugn/go-streams"
)

// FilterPredicate represents a filter predicate (boolean-valued function).
type FilterPredicate[T any] func(T) bool

// Filter filters incoming elements using a filter predicate.
// If an element matches the predicate, the element is passed downstream.
// If not, the element is discarded.
//
// in  -- 1 -- 2 ---- 3 -- 4 ------ 5 --
//
// [ -------- FilterPredicate -------- ]
//
// out -- 1 -- 2 ------------------ 5 --
type Filter[T any] struct {
	filterPredicate FilterPredicate[T]
	in              chan any
	out             chan any
	parallelism     int
}

// Verify Filter satisfies the Flow interface.
var _ streams.Flow = (*Filter[any])(nil)

// NewFilter returns a new Filter operator.
// T specifies the incoming and the outgoing element type.
//
// filterPredicate is a function that accepts an element of type T and returns true
// if the element should be included in the output stream, and false if it should be
// filtered out.
// parallelism specifies the number of goroutines to use for parallel processing. If
// the order of elements in the output stream must be preserved, set parallelism to 1.
//
// NewFilter will panic if parallelism is less than 1.
func NewFilter[T any](filterPredicate FilterPredicate[T], parallelism int) *Filter[T] {
	_ = "STUB: not implemented"
	return nil
}

// start processing stream elements

// Via asynchronously streams data to the given Flow and returns it.
func (f *Filter[T]) Via(flow streams.Flow) streams.Flow {
	_ = "STUB: not implemented"
	return *new(streams.Flow)
}

// To streams data to the given Sink and blocks until the Sink has completed
// processing all data.
func (f *Filter[T]) To(sink streams.Sink) { _ = "STUB: not implemented"; return }

// Out returns the output channel of the Filter operator.
func (f *Filter[T]) Out() <-chan any {
	_ = "STUB: not implemented"

	// In returns the input channel of the Filter operator.
	return nil
}

func (f *Filter[T]) In() chan<- any { _ = "STUB: not implemented"; return nil }

func (f *Filter[T]) transmit(inlet streams.Inlet) { _ = "STUB: not implemented"; return }

// stream reads elements from the input channel, filters them using the
// filterPredicate, and sends the filtered elements to the output channel.
// It uses a pool of goroutines to process elements in parallel.
func (f *Filter[T]) stream() { _ = "STUB: not implemented"; return }

// create a pool of worker goroutines

// wait for worker goroutines to finish processing inbound elements

// close the output channel
