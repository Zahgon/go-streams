package flow

import (
	"github.com/reugn/go-streams"
)

// DoStream streams data from the outlet to inlet.
func DoStream(outlet streams.Outlet, inlet streams.Inlet) { _ = "STUB: not implemented"; return }

// Split splits the stream into two flows according to the given boolean predicate.
// T specifies the incoming and outgoing element type.
func Split[T any](outlet streams.Outlet, predicate func(T) bool) [2]streams.Flow {
	_ = "STUB: not implemented"
	return nil
}

// FanOut creates a number of identical flows from the single outlet.
// This can be useful when writing to multiple sinks is required.
func FanOut(outlet streams.Outlet, magnitude int) []streams.Flow {
	_ = "STUB: not implemented"
	return nil
}

// RoundRobin creates a balanced number of flows from the single outlet.
// This can be useful when work can be parallelized across multiple cores.
func RoundRobin(outlet streams.Outlet, magnitude int) []streams.Flow {
	_ = "STUB: not implemented"
	return nil
}

// Merge merges multiple flows into a single flow.
// When all specified outlets are closed, the resulting flow will close.
func Merge(outlets ...streams.Flow) streams.Flow {
	_ = "STUB: not implemented"
	return *new(streams.Flow)
}

// close the in channel on the last outlet close.

// ZipWith combines elements from multiple input streams using a combiner function.
// It returns a new Flow with the resulting values. The combiner function is called
// with a slice of elements, where each element is taken from each input outlet.
// The elements in the slice will be in the order of outlets. If an outlet
// is closed, its corresponding element in the slice will be the zero value.
// The returned Flow will close when all the input outlets are closed.
//
// It will panic if provided less than two outlets, or if any of the outlets has an
// element type other than T.
func ZipWith[T, R any](combine func([]T) R, outlets ...streams.Outlet) streams.Flow {
	_ = "STUB: not implemented"
	// validate outlets length
	return *new(streams.Flow)
}

// asynchronously populate the flow with zipped elements

// initialize the slice to contain one element per outlet

// fill zero elements for the closed outlets

// set the value from the head outlet

// read elements from subsequent outlets

// this read will block until an element is available
// for the outlet, or it is closed by the upstream

// send the result of the combiner function downstream;
// at this point zipped has at least one non-empty value
// taken from the current head

// when the head channel is closed move the head to the next
// outlet and advance the tail slice

// last iteration

// all provided outlets are closed

// Flatten creates a Flow to flatten the stream of slices.
// T specifies the outgoing element type, and the incoming element type is []T.
func Flatten[T any](parallelism int) streams.Flow {
	_ = "STUB: not implemented"
	return *new(streams.Flow)
}
