package gcp

import (
	"context"
	"io"
	"log/slog"

	"cloud.google.com/go/storage"
	"github.com/reugn/go-streams"
)

// StorageSourceConfig represents the configuration options for the GCP Storage
// source connector.
type StorageSourceConfig struct {
	// The name of the storage bucket to read from.
	Bucket string
	// The path within the bucket to use. If empty, the root of the
	// bucket will be used.
	Prefix string
	// Delimiter can be used to restrict the results to only the objects in
	// the given "directory". Without the delimiter, the entire tree under
	// the prefix is returned.
	Delimiter string
}

// StorageSource represents the Google Cloud Storage source connector.
type StorageSource struct {
	client *storage.Client
	config *StorageSourceConfig
	out    chan any

	logger *slog.Logger
}

var _ streams.Source = (*StorageSource)(nil)

// NewStorageSource returns a new [StorageSource].
// The connector reads all objects within the configured path and transmits
// them as an [StorageObject] through the output channel.
func NewStorageSource(ctx context.Context, client *storage.Client,
	config *StorageSourceConfig, logger *slog.Logger) *StorageSource {
	_ = "STUB: not implemented"
	return nil
}

// read objects and send them downstream

func (s *StorageSource) readObjects(ctx context.Context) { _ = "STUB: not implemented"; return }

// check if the bucket exists

// create objects iterator

// iterate over the objects in the bucket

// If the previous call to Next returned an error other than iterator.Done,
// all subsequent calls will return the same error. To continue iteration,
// a new `ObjectIterator` must be created.

// create a new reader to read the contents of the object

// send the object downstream

// Via asynchronously streams data to the given Flow and returns it.
func (s *StorageSource) Via(operator streams.Flow) streams.Flow {
	_ = "STUB: not implemented"
	return *new(streams.Flow)
}

// Out returns the output channel of the StorageSource connector.
func (s *StorageSource) Out() <-chan any {
	_ = "STUB: not implemented"

	// StorageObject contains details of the GCP Storage object.
	return nil
}

type StorageObject struct {
	// Key is the object name including any subdirectories.
	// For example, "directory/file.json".
	Key string
	// Data is an [io.ReadCloser] representing the binary content of the object.
	Data io.ReadCloser
}

// StorageSinkConfig represents the configuration options for the GCP Storage
// sink connector.
type StorageSinkConfig struct {
	// The name of the GCP Storage bucket to write to.
	Bucket string
	// The number of concurrent workers to use when writing data to GCP Storage.
	// The default is 1.
	Parallelism int
}

// StorageSink represents the Google Cloud Storage sink connector.
type StorageSink struct {
	client *storage.Client
	config *StorageSinkConfig
	in     chan any

	done   chan struct{}
	logger *slog.Logger
}

var _ streams.Sink = (*StorageSink)(nil)

// NewStorageSink returns a new [StorageSink].
// Incoming elements are expected to be of the [StorageObject] type. These will
// be uploaded to the configured bucket using their key field as the path.
func NewStorageSink(ctx context.Context, client *storage.Client,
	config *StorageSinkConfig, logger *slog.Logger) *StorageSink {
	_ = "STUB: not implemented"
	return nil
}

// start writing incoming data

// writeObjects writes incoming stream data elements to GCP Storage using the
// configured parallelism.
func (s *StorageSink) writeObjects(ctx context.Context) {
	_ = "STUB: not implemented"
	// signal data processing completion
	return
}

// wait for all writers to exit

// writeObject writes a single object to GCP Storage.
func (s *StorageSink) writeObject(ctx context.Context, bucketHandle *storage.BucketHandle,
	object *StorageObject) error {
	_ = "STUB: not implemented"
	return nil
}

// writes will be retried on transient errors from the server

// In returns the input channel of the StorageSink connector.
func (s *StorageSink) In() chan<- any {
	_ = "STUB: not implemented"

	// AwaitCompletion blocks until the StorageSink connector has completed
	// processing all the received data.
	return nil
}

func (s *StorageSink) AwaitCompletion() { _ = "STUB: not implemented"; return }
