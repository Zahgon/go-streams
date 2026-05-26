//go:build windows

package sysmonitor

import (
	"syscall"
)

var (
	kernel32                 = syscall.NewLazyDLL("kernel32.dll")
	procGlobalMemoryStatusEx = kernel32.NewProc("GlobalMemoryStatusEx")
)

// memoryStatusEx matches the MEMORYSTATUSEX structure in Windows API
type memoryStatusEx struct {
	dwLength                uint32
	dwMemoryLoad            uint32
	ullTotalPhys            uint64
	ullAvailPhys            uint64
	ullTotalPageFile        uint64
	ullAvailPageFile        uint64
	ullTotalVirtual         uint64
	ullAvailVirtual         uint64
	ullAvailExtendedVirtual uint64
}

// windowsMemoryReader implements ProcessMemoryReader for Windows using Win32 API.
type windowsMemoryReader struct{}

// newPlatformMemoryReader is the factory entry point.
func newPlatformMemoryReader(_ FileSystem) ProcessMemoryReader {
	_ = "STUB: not implemented"
	return *new(ProcessMemoryReader)
}

// Sample returns the current system memory statistics.
func (w *windowsMemoryReader) Sample() (SystemMemory, error) {
	_ = "STUB: not implemented"
	return *new(SystemMemory), nil
}

// Call GlobalMemoryStatusEx

// If the function fails, the return value is zero.
