package extension

import (
	"github.com/reugn/go-streams"
)

// FileSource represents an inbound connector that creates a stream of
// elements from a file. Each line in the file is emitted as a string.
type FileSource struct {
	fileName string
	in       chan any

	opts options
}

var _ streams.Source = (*FileSource)(nil)

// NewFileSource returns a new FileSource connector.
func NewFileSource(fileName string, opts ...Opt) *FileSource { _ = "STUB: not implemented"; return nil }

// apply functional options to configure the source

// asynchronously send file data downstream

// process reads the file line by line and sends each line to the output channel.
func (fs *FileSource) process() { _ = "STUB: not implemented"; return }

// send the file line downstream

// check for errors that occurred during scanning

// Via asynchronously streams data to the given Flow and returns it.
func (fs *FileSource) Via(operator streams.Flow) streams.Flow {
	_ = "STUB: not implemented"
	return *new(streams.Flow)
}

// Out returns the output channel of the FileSource connector.
func (fs *FileSource) Out() <-chan any {
	_ = "STUB: not implemented"

	// FileSink represents an outbound connector that writes streaming data
	// to a file.
	return nil
}

type FileSink struct {
	fileName string
	in       chan any
	done     chan struct{}

	opts options
}

var _ streams.Sink = (*FileSink)(nil)

// NewFileSink returns a new FileSink connector.
func NewFileSink(fileName string, opts ...Opt) *FileSink { _ = "STUB: not implemented"; return nil }

// apply functional options to configure the sink

// asynchronously process stream data

// process reads data from the input channel and writes it to the file.
func (fs *FileSink) process() { _ = "STUB: not implemented"; return }

// cancel the source context

// discard buffered input elements

// Write the processed string element to the file. Use the specified
// retry function to retry if an error occurs.
// If failed to write, cancel the source context, drain the input
// channel and terminate the stream processing.

// cancel the source context

// discard buffered input elements

// In returns the input channel of the FileSink connector.
func (fs *FileSink) In() chan<- any {
	_ = "STUB: not implemented"

	// AwaitCompletion blocks until the FileSink has completed processing and
	// flushing all data to the file.
	return nil
}

func (fs *FileSink) AwaitCompletion() { _ = "STUB: not implemented"; return }
