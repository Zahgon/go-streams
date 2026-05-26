package testutil

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// MockSink is a mock implementation of a sink for testing.
type MockSink struct {
	in         chan any
	completion chan struct{}
	completed  atomic.Bool
}

// NewMockSink creates a new MockSink with the given channel.
func NewMockSink(in chan any, completion chan struct{}) *MockSink {
	_ = "STUB: not implemented"
	return nil
}

func (m *MockSink) In() chan<- any { _ = "STUB: not implemented"; return nil }

func (m *MockSink) AwaitCompletion() { _ = "STUB: not implemented"; return }

// MockSinkWithChannelDrain is a mock sink that automatically drains its input channel.
type MockSinkWithChannelDrain struct {
	in   chan any
	done chan struct{}
}

func (m *MockSinkWithChannelDrain) In() chan<- any { _ = "STUB: not implemented"; return nil }

func (m *MockSinkWithChannelDrain) AwaitCompletion() {
	_ = "STUB: not implemented"

	// GetChannel returns the receive-only channel for reading data.
	return
}

func (m *MockSinkWithChannelDrain) GetChannel() <-chan any {
	_ = "STUB: not implemented"

	// NewMockSinkWithChannelDrain creates a mock sink that drains the channel like real sinks do.
	return nil
}

func NewMockSinkWithChannelDrain() *MockSinkWithChannelDrain { _ = "STUB: not implemented"; return nil }

// CollectDataFromChannel collects all data from a channel into a slice.
// If the channel is buffered, we reserve that capacity up front.
func CollectDataFromChannel(ch <-chan any) []any { _ = "STUB: not implemented"; return nil }

// CollectDataFromChannelWithMutex collects data from channel using mutex for thread safety.
func CollectDataFromChannelWithMutex(ch <-chan any, received *[]any, mu *sync.Mutex, done chan struct{}) {
	_ = "STUB: not implemented"
	return
}

// VerifyChannelClosed checks that a channel is closed within a timeout.
func VerifyChannelClosed(t *testing.T, ch <-chan any, timeout time.Duration) {
	_ = "STUB: not implemented"
	return
}

// MockInlet is a mock implementation of an inlet for testing.
type MockInlet struct {
	in chan any
}

// NewMockInlet creates a new MockInlet with the given channel.
func NewMockInlet(in chan any) *MockInlet { _ = "STUB: not implemented"; return nil }

func (m *MockInlet) In() chan<- any { _ = "STUB: not implemented"; return nil }
