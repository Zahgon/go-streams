package flow

import (
	"sync"
	"time"

	"github.com/reugn/go-streams"
)

// SessionWindow generates groups of elements by sessions of activity.
// Session windows do not overlap and do not have a fixed start and end time.
// T indicates the incoming element type, and the outgoing element type is []T.
type SessionWindow[T any] struct {
	mu            sync.Mutex
	inactivityGap time.Duration
	buffer        []T

	in    chan any
	out   chan any
	reset chan struct{}
	done  chan struct{}
}

// Verify SessionWindow satisfies the Flow interface.
var _ streams.Flow = (*SessionWindow[any])(nil)

// NewSessionWindow returns a new SessionWindow operator.
// T specifies the incoming element type, and the outgoing element type is []T.
//
// inactivityGap is the gap of inactivity that closes a session window when occurred.
func NewSessionWindow[T any](inactivityGap time.Duration) *SessionWindow[T] {
	_ = "STUB: not implemented"
	return nil
}

// start buffering incoming stream elements

// emit a session window based on the gap of inactivity

// Via asynchronously streams data to the given Flow and returns it.
func (sw *SessionWindow[T]) Via(flow streams.Flow) streams.Flow {
	_ = "STUB: not implemented"
	return *new(streams.Flow)
}

// To streams data to the given Sink and blocks until the Sink has completed
// processing all data.
func (sw *SessionWindow[T]) To(sink streams.Sink) { _ = "STUB: not implemented"; return }

// Out returns the output channel of the SessionWindow operator.
func (sw *SessionWindow[T]) Out() <-chan any {
	_ = "STUB: not implemented"

	// In returns the input channel of the SessionWindow operator.
	return nil
}

func (sw *SessionWindow[T]) In() chan<- any {
	_ = "STUB: not implemented"

	// transmit submits closed windows to the next Inlet.
	return nil
}

func (sw *SessionWindow[T]) transmit(inlet streams.Inlet) { _ = "STUB: not implemented"; return }

// receive buffers the incoming elements.
// It resets the inactivity timer on each new element.
func (sw *SessionWindow[T]) receive() { _ = "STUB: not implemented"; return }

// signal to reset the inactivity timer

// notifyTimerReset sends a notification to reset the inactivity timer.
func (sw *SessionWindow[T]) notifyTimerReset() { _ = "STUB: not implemented"; return }

// emit captures and emits a session window based on the gap of inactivity.
// When this period expires, the current session closes and subsequent elements
// are assigned to a new session window.
func (sw *SessionWindow[T]) emit() { _ = "STUB: not implemented"; return }

// dispatchWindow creates a window from buffered elements and resets the buffer.
// It sends the slice of elements to the output channel if the window is not empty.
func (sw *SessionWindow[T]) dispatchWindow() { _ = "STUB: not implemented"; return }

// send elements if the window is not empty
