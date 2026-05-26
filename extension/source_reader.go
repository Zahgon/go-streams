package extension

import (
	"io"

	"github.com/reugn/go-streams"
)

// ElementReader reads and parses an element from the provided io.Reader.
// It returns the parsed element as a byte slice or an error if parsing fails.
// Implementations should handle io.EOF appropriately to signal the end of the stream.
type ElementReader func(io.Reader) ([]byte, error)

// ReaderSource represents an inbound connector that reads elements from an io.Reader.
// It uses an ElementReader function to parse elements from the stream.
type ReaderSource struct {
	reader        io.ReadCloser
	elementReader ElementReader
	out           chan any

	opts options
}

var _ streams.Source = (*ReaderSource)(nil)

// NewReaderSource returns a new ReaderSource connector.
// It takes an io.ReadCloser, an ElementReader function, and optional configuration options.
func NewReaderSource(reader io.ReadCloser, elementReader ElementReader,
	opts ...Opt) (*ReaderSource, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// apply functional options to configure the source

// asynchronously send element bytes downstream

// process reads elements from the reader, parses them using the ElementReader,
// and sends them to the output channel.
func (s *ReaderSource) process() { _ = "STUB: not implemented"; return }

// emitElement sends the element downstream to the output channel if the context
// is not canceled and the element is not empty.
func (s *ReaderSource) emitElement(element []byte) { _ = "STUB: not implemented"; return }

// Via asynchronously streams data to the given Flow and returns it.
func (s *ReaderSource) Via(operator streams.Flow) streams.Flow {
	_ = "STUB: not implemented"
	return *new(streams.Flow)
}

// Out returns the output channel of the ReaderSource connector.
func (s *ReaderSource) Out() <-chan any { _ = "STUB: not implemented"; return nil }
