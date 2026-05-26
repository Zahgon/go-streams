package aws

import (
	"context"
	"io"
	"log/slog"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/reugn/go-streams"
)

const s3DefaultChunkSize = 5 * 1024 * 1024 // 5 MB

// S3SourceConfig represents the configuration options for the S3 source
// connector.
type S3SourceConfig struct {
	// The name of the S3 bucket to read from.
	Bucket string
	// The path within the bucket to use. If empty, the root of the
	// bucket will be used.
	Path string
	// The number of concurrent workers to use when reading data from S3.
	// The default is 1.
	Parallelism int
	// The size of chunks in bytes to use when reading data from S3.
	// The default is 5 MB.
	ChunkSize int
}

// S3Source represents the AWS S3 source connector.
type S3Source struct {
	client   *s3.Client
	config   *S3SourceConfig
	objectCh chan string
	out      chan any

	logger *slog.Logger
}

var _ streams.Source = (*S3Source)(nil)

// NewS3Source returns a new [S3Source].
// The connector reads all objects within the configured path and transmits
// them as an [S3Object] through the output channel.
func NewS3Source(ctx context.Context, client *s3.Client,
	config *S3SourceConfig, logger *slog.Logger) *S3Source {
	_ = "STUB: not implemented"
	return nil
}

// list objects in the configured path

// read the objects and send data downstream

// listObjects reads the list of objects in the configured path and streams
// the keys to the objectCh channel.
func (s *S3Source) listObjects(ctx context.Context) { _ = "STUB: not implemented"; return }

// close the objects channel

// getObjects reads the objects data and sends it downstream.
func (s *S3Source) getObjects(ctx context.Context) { _ = "STUB: not implemented"; return }

// send the read data downstream as an S3Object

// wait for all object readers to exit

// close the output channel

// Via asynchronously streams data to the given Flow and returns it.
func (s *S3Source) Via(operator streams.Flow) streams.Flow {
	_ = "STUB: not implemented"
	return *new(streams.Flow)
}

// Out returns the output channel of the S3Source connector.
func (s *S3Source) Out() <-chan any {
	_ = "STUB: not implemented"

	// S3Object contains details of the S3 object.
	return nil
}

type S3Object struct {
	// Key is the object name including any subdirectories.
	// For example, "directory/file.json".
	Key string
	// Data is an [io.Reader] representing the binary content of the object.
	// This can be a file, a buffer, or any other type that implements the
	// io.Reader interface.
	Data io.Reader
}

// S3SinkConfig represents the configuration options for the S3 sink
// connector.
type S3SinkConfig struct {
	// The name of the S3 bucket to write to.
	Bucket string
	// The number of concurrent workers to use when writing data to S3.
	// The default is 1.
	Parallelism int
}

// S3Sink represents the AWS S3 sink connector.
type S3Sink struct {
	client *s3.Client
	config *S3SinkConfig
	in     chan any

	done   chan struct{}
	logger *slog.Logger
}

var _ streams.Sink = (*S3Sink)(nil)

// NewS3Sink returns a new [S3Sink].
// Incoming elements are expected to be of the [S3Object] type. These will
// be uploaded to the configured bucket using their key field as the path.
func NewS3Sink(ctx context.Context, client *s3.Client,
	config *S3SinkConfig, logger *slog.Logger) *S3Sink {
	_ = "STUB: not implemented"
	return nil
}

// start writing incoming data

// writeObjects writes incoming stream data elements to S3 using the
// configured parallelism.
func (s *S3Sink) writeObjects(ctx context.Context) {
	_ = "STUB: not implemented"
	// signal data processing completion
	return
}

// wait for all writers to exit

// writeObject writes a single object to S3.
func (s *S3Sink) writeObject(ctx context.Context, putObject *S3Object) error {
	_ = "STUB: not implemented"
	return nil
}

// In returns the input channel of the S3Sink connector.
func (s *S3Sink) In() chan<- any {
	_ = "STUB: not implemented"

	// AwaitCompletion blocks until the S3Sink connector has processed all the received data.
	return nil
}

func (s *S3Sink) AwaitCompletion() { _ = "STUB: not implemented"; return }
