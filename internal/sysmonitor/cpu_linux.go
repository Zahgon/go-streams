//go:build linux

package sysmonitor

import (
	"time"
)

// linuxProcessSampler samples CPU usage for the current process on Linux
type linuxProcessSampler struct {
	fs          FileSystem
	pid         int
	lastUTime   float64
	lastSTime   float64
	lastSample  time.Time
	lastPercent float64
	clockTicks  int64
}

// newPlatformCPUSampler is the factory entry point used by cpu.go
func newPlatformCPUSampler(fs FileSystem) (ProcessCPUSampler, error) {
	_ = "STUB: not implemented"
	return *new(ProcessCPUSampler), nil
}

// We attempt to get clock ticks using the provided FS.
// If it fails, we fallback to 100.

// Sample returns the CPU usage percentage since the last sample
func (s *linuxProcessSampler) Sample(deltaTime time.Duration) float64 {
	_ = "STUB: not implemented"
	return 0
}

// First sample - try to initialize

// If we can't read process times, still mark as initialized to avoid repeated attempts

// Return last known value on error

// If called too frequently, return cached value to avoid jitter

// Convert ticks to seconds and calculate CPU usage

// Normalized to 0-100% (divides by numCPU for system-wide metric)

// Safety check

// Reset clears sampler state for a new session
func (s *linuxProcessSampler) Reset() { _ = "STUB: not implemented"; return }

// IsInitialized returns true if at least one sample has been taken
func (s *linuxProcessSampler) IsInitialized() bool { _ = "STUB: not implemented"; return false }

// readProcessTimes reads CPU times from /proc/<pid>/stat (returns ticks)
func (s *linuxProcessSampler) readProcessTimes() (utime, stime int64, err error) {
	_ = "STUB: not implemented"
	return 0, 0, nil
}

// utime=field[13], stime=field[14]

// getClockTicks reads clock ticks per second from /proc/self/auxv (AT_CLKTCK=17)
func getClockTicks(fs FileSystem) (int64, error) { _ = "STUB: not implemented"; return 0, nil }

// fallback

// Try 64-bit format first (16 bytes per entry)

// AT_CLKTCK

// Try 32-bit format (8 bytes per entry)

// fallback

// parseAuxv32 parses 32-bit auxv format
func parseAuxv32(data []byte) (int64, error) { _ = "STUB: not implemented"; return 0, nil }

// AT_CLKTCK
