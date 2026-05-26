//go:build windows

package sysmonitor

import (
	"syscall"
	"time"
)

// windowsProcessSampler samples CPU usage for the current process on Windows
type windowsProcessSampler struct {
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
func (s *windowsProcessSampler) Sample(deltaTime time.Duration) float64 {
	_ = "STUB: not implemented"
	return 0
}

// If we have a previous valid sample, return it; otherwise return 0

// GetProcessTimes returns sum of all threads across all cores

// Normalized to 0-100% (divides by numCPU for system-wide metric)

// Safety check

// Handle negative deltas (can happen due to clock adjustments or process restarts)

// Reset clears sampler state for a new session
func (s *windowsProcessSampler) Reset() { _ = "STUB: not implemented"; return }

// IsInitialized returns true if at least one sample has been taken
func (s *windowsProcessSampler) IsInitialized() bool { _ = "STUB: not implemented"; return false }

// getProcessCPUTimes retrieves CPU times via GetProcessTimes (returns FILETIME)
func getProcessCPUTimes(pid int) (syscall.Filetime, syscall.Filetime, error) {
	_ = "STUB: not implemented"
	return *new(syscall.Filetime), *new(syscall.Filetime), nil
}

// Try PROCESS_QUERY_LIMITED_INFORMATION first (works on more Windows versions)
// Fall back to PROCESS_QUERY_INFORMATION if that fails

// Define constant here since we can't depend on x/sys/windows

// Fallback to PROCESS_QUERY_INFORMATION

// convertFiletimeToSeconds converts FILETIME (100ns intervals) to seconds
func convertFiletimeToSeconds(ft syscall.Filetime) float64 {
	_ = "STUB: not implemented"
	// Join high/low into single 64-bit integer
	return 0
}

// 1 tick = 100ns = 0.0000001 seconds

// getCurrentCPUTimes reads CPU times for the process (returns seconds)
func (s *windowsProcessSampler) getCurrentCPUTimes() (utime, stime float64, err error) {
	_ = "STUB: not implemented"
	return 0, 0, nil
}
