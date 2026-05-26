package flow

import (
	"sync"
	"time"

	"github.com/reugn/go-streams"
)

// TumblingWindow assigns each element to a window of a specified window size.
// Tumbling windows have a fixed size and do not overlap.
// T indicates the incoming element type, and the outgoing element type is []T.
type TumblingWindow[T any] struct {
	mu         sync.Mutex
	windowSize time.Duration
	buffer     []T

	in   chan any
	out  chan any
	done chan struct{}
}

// Verify TumblingWindow satisfies the Flow interface.
var _ streams.Flow = (*TumblingWindow[any])(nil)

// NewTumblingWindow returns a new TumblingWindow operator.
// T specifies the incoming element type, and the outgoing element type is []T.
//
// size is the Duration of generated windows.
func NewTumblingWindow[T any](size time.Duration) *TumblingWindow[T] {
	_ = "STUB: not implemented"
	return nil
}

// start buffering incoming stream elements

// capture and emit a new window based on the fixed time interval

// Via asynchronously streams data to the given Flow and returns it.
func (tw *TumblingWindow[T]) Via(flow streams.Flow) streams.Flow {
	_ = "STUB: not implemented"
	return *new(streams.Flow)
}

// To streams data to the given Sink and blocks until the Sink has completed
// processing all data.
func (tw *TumblingWindow[T]) To(sink streams.Sink) { _ = "STUB: not implemented"; return }

// Out returns the output channel of the TumblingWindow operator.
func (tw *TumblingWindow[T]) Out() <-chan any {
	_ = "STUB: not implemented"

	// In returns the input channel of the TumblingWindow operator.
	return nil
}

func (tw *TumblingWindow[T]) In() chan<- any {
	_ = "STUB: not implemented"

	// transmit submits closed windows to the next Inlet.
	return nil
}

func (tw *TumblingWindow[T]) transmit(inlet streams.Inlet) { _ = "STUB: not implemented"; return }

// receive buffers the incoming elements.
func (tw *TumblingWindow[T]) receive() { _ = "STUB: not implemented"; return }

// emit captures and emits a new window based on the fixed time interval.
func (tw *TumblingWindow[T]) emit() { _ = "STUB: not implemented"; return }

// dispatchWindow creates a window from buffered elements and resets the buffer.
// It sends the slice of elements to the output channel if the window is not empty.
func (tw *TumblingWindow[T]) dispatchWindow() { _ = "STUB: not implemented"; return }

// send elements if the window is not empty
