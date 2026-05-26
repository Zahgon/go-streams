//go:build !linux && !windows && (!darwin || !cgo)

package sysmonitor

// fallbackMemoryReader is a placeholder for unsupported platforms.
type fallbackMemoryReader struct{}

// newPlatformMemoryReader is the factory entry point.
func newPlatformMemoryReader(_ FileSystem) ProcessMemoryReader {
	_ = "STUB: not implemented"
	return *new(ProcessMemoryReader)
}

// Sample returns an error indicating that memory monitoring is not supported.
func (f *fallbackMemoryReader) Sample() (SystemMemory, error) {
	_ = "STUB: not implemented"
	return *new(SystemMemory), nil
}

// Darwin memory monitoring is not supported on platforms that don't have CGO enabled.
