package main

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/storage/azblob"
	"github.com/reugn/go-streams"
	"github.com/reugn/go-streams/extension"
)

const (
	azuriteAccountName = "devstoreaccount1"
	azuriteAccountKey  = "Eby8vdM02xNOcqFlqUwJPLlmEtlCDXJ1OUzFT50uSRZ6IFsuFq2UVErCz4I6tq/K1SZFPTOtr/KBHBeksoGMGw=="

	testServiceAddress = "http://127.0.0.1:10000/devstoreaccount1"
	testContainerName  = "container1"
)

// Use the Azurite emulator for local Azure Blob storage environment.
//
//	docker run -p 10000:10000 mcr.microsoft.com/azure-storage/azurite \
//			azurite-blob --blobHost 0.0.0.0 --blobPort 10000
func main() {
	ctx := context.Background()
	client := newBlobClient()

	if _, err := client.CreateContainer(ctx, testContainerName, nil); err != nil {
		log.Print(err)
	}

	// load blobs from a channel source
	newChanSource().
		Via(toBlobStorageFlow()).
		To(newBlobSink(ctx, client))

	// read blob data to stdout
	newBlobSource(ctx, client).
		Via(readBlobStorageFlow()).
		To(extension.NewStdoutSink())

	// clean up the container
	cleanUp(ctx, client)
}

func newBlobClient() *azblob.Client { _ = "STUB: not implemented"; return nil }

func newBlobSource(ctx context.Context, client *azblob.Client) streams.Source {
	_ = "STUB: not implemented"
	return *new(streams.Source)
}

func newBlobSink(ctx context.Context, client *azblob.Client) streams.Sink {
	_ = "STUB: not implemented"
	return *new(streams.Sink)
}

func newChanSource() streams.Source { _ = "STUB: not implemented"; return *new(streams.Source) }

func toBlobStorageFlow() streams.Flow { _ = "STUB: not implemented"; return *new(streams.Flow) }

func getKey(value string) string {
	_ = "STUB: not implemented"

	// add a subfolder
	return ""
}

func readBlobStorageFlow() streams.Flow { _ = "STUB: not implemented"; return *new(streams.Flow) }

func cleanUp(ctx context.Context, client *azblob.Client) { _ = "STUB: not implemented"; return }
