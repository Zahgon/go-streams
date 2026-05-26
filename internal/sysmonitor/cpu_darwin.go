//go:build darwin

package sysmonitor

import (
	"time"
)

// darwinProcessSampler samples CPU usage for the current process on macOS
type darwinProcessSampler struct {
	pid         int
	lastUTime   float64
	lastSTime   float64
	lastSample  time.Time
	lastPercent float64
}

// newPlatformCPUSampler matches the factory signature required by cpu.go.
func newPlatformCPUSampler(_ FileSystem) (ProcessCPUSampler, error) {
	_ = "STUB: not implemented"
	return *new(ProcessCPUSampler), nil
}

// Sample returns the CPU usage percentage since the last sample
func (s *darwinProcessSampler) Sample(deltaTime time.Duration) float64 {
	_ = "STUB: not implemented"
	return 0
}

// Normalized to 0-100% (divides by numCPU for system-wide metric)

// Safety check

// Reset clears sampler state for a new session
func (s *darwinProcessSampler) Reset() { _ = "STUB: not implemented"; return }

// IsInitialized returns true if at least one sample has been taken
func (s *darwinProcessSampler) IsInitialized() bool { _ = "STUB: not implemented"; return false }

// readProcessTimesDarwin reads CPU times via syscall.Getrusage (returns seconds)
func (s *darwinProcessSampler) readProcessTimesDarwin() (utime, stime float64, err error) {
	_ = "STUB: not implemented"
	return 0, 0, nil
}

// Convert Timeval (Sec/Usec) to float64 seconds
