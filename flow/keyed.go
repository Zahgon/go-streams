package flow

import (
	"sync"

	"github.com/reugn/go-streams"
)

// Keyed represents a flow where stream elements are partitioned by key
// using a provided key selector function.
type Keyed[K comparable, V any] struct {
	keySelector func(V) K
	keyedFlows  map[K]streams.Flow
	operators   []func() streams.Flow

	in  chan any
	out chan any
}

// Verify Keyed satisfies the Flow interface.
var _ streams.Flow = (*Keyed[int, any])(nil)

// NewKeyed returns a new Keyed operator. This operator splits an input stream
// into multiple sub-streams based on keys extracted from the elements using
// the keySelector function.
//
// Each of these individual streams is then transformed by the provided chain
// of operators, and the results are sent to the output channel. Due to the
// concurrent processing of each keyed stream, the order of elements in the
// output channel is not deterministic and may not reflect the original order
// of elements in the input stream.
//
// Each operator supplier must return a new instance of the flow to ensure
// that each keyed stream has its own independent state.
//
// Example:
//
//	newSlidingWindow := func() streams.Flow {
//		return flow.NewSlidingWindow[event](10*time.Second, time.Second)
//	}
//
//	newMap := func() streams.Flow {
//		return flow.NewMap(func(events []event) event {
//			return events[len(events)-1]
//		}, 1)
//	}
//
//	keyed := flow.NewKeyed(func(e event) string {
//		return e.serial
//	}, newSlidingWindow, newMap)
//
// If no operators are provided, NewKeyed will panic.
func NewKeyed[K comparable, V any](
	keySelector func(V) K, operators ...func() streams.Flow,
) *Keyed[K, V] {
	_ = "STUB: not implemented"
	return nil
}

// start stream processing

// stream routes incoming elements to keyed workflows and consolidates
// the results into the output channel of the Keyed flow.
func (k *Keyed[K, V]) stream() { _ = "STUB: not implemented"; return }

// extract element's key using the selector

// retrieve the keyed flow for the key

// send the element downstream

// close all keyed streams

// wait for all keyed streams to complete

// Via asynchronously streams data to the given Flow and returns it.
func (k *Keyed[K, V]) Via(flow streams.Flow) streams.Flow {
	_ = "STUB: not implemented"
	return *new(streams.Flow)
}

// To streams data to the given Sink and blocks until the Sink has completed
// processing all data.
func (k *Keyed[K, V]) To(sink streams.Sink) { _ = "STUB: not implemented"; return }

// Out returns the output channel of the Keyed operator.
func (k *Keyed[K, V]) Out() <-chan any {
	_ = "STUB: not implemented"

	// In returns the input channel of the Keyed operator.
	return nil
}

func (k *Keyed[K, V]) In() chan<- any {
	_ = "STUB: not implemented"

	// transmit submits keyed elements to the next Inlet.
	return nil
}

func (k *Keyed[K, V]) transmit(inlet streams.Inlet) { _ = "STUB: not implemented"; return }

// getKeyedFlow retrieves a keyed workflow associated with the provided key.
// If the workflow has not yet been initiated, it will be created and a
// goroutine will be launched to handle the stream.
func (k *Keyed[K, V]) getKeyedFlow(key K, wg *sync.WaitGroup) streams.Flow {
	_ = "STUB: not implemented"
	// try to retrieve the keyed flow from the map
	return *new(streams.Flow)
}

// this is the first element for the key

// build the workflow

// start a goroutine to forward processed elements from the
// keyed workflow to the output channel

// associate the key with the workflow
