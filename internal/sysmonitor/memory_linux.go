//go:build linux

package sysmonitor

import (
	"io"
	"sync"
)

// linuxMemoryReader implements ProcessMemoryReader for Linux.
// It encapsulates the logic for auto-detecting Cgroup/Host memory stats.
type linuxMemoryReader struct {
	// delegate is the active strategy (CgroupV2, CgroupV1, or Host).
	delegate func() (SystemMemory, error)
	fs       FileSystem
	mu       sync.RWMutex
	once     sync.Once
}

// newPlatformMemoryReader is the factory entry point used by memory.go.
func newPlatformMemoryReader(fs FileSystem) ProcessMemoryReader {
	_ = "STUB: not implemented"
	return *new(ProcessMemoryReader)
}

// Sample returns the current system memory statistics.
// It lazily initializes the correct strategy (Cgroup vs Host) on the first call.
func (m *linuxMemoryReader) Sample() (SystemMemory, error) {
	_ = "STUB: not implemented"
	return *new(SystemMemory), nil
}

// detectEnvironment checks for Cgroups and sets the appropriate delegate strategy.
func (m *linuxMemoryReader) detectEnvironment() {
	_ = "STUB: not implemented"
	// 1. Try Cgroup V2
	return
}

// 2. Try Cgroup V1

// 3. Fallback to Host /proc/meminfo

// readHostMemory reads memory info from /proc/meminfo (via FS abstraction)
func (m *linuxMemoryReader) readHostMemory() (SystemMemory, error) {
	_ = "STUB: not implemented"
	return *new(SystemMemory), nil
}

// makeCgroupV2Strategy returns a function bound to the current FS instance
func (m *linuxMemoryReader) makeCgroupV2Strategy() func() (SystemMemory, error) {
	_ = "STUB: not implemented"
	return nil
}

// makeCgroupV1Strategy returns a function bound to the current FS instance
func (m *linuxMemoryReader) makeCgroupV1Strategy() func() (SystemMemory, error) {
	_ = "STUB: not implemented"
	return nil
}

// cgroupFilesExist checks if the required cgroup files exist and are readable
func (m *linuxMemoryReader) cgroupFilesExist(config cgroupMemoryConfig) bool {
	_ = "STUB: not implemented"
	// Check if all required files can be read
	return false
}

type cgroupMemoryConfig struct {
	usagePath      string
	limitPath      string
	statPath       string
	statKey        string
	version        string
	checkUnlimited bool
}

var (
	cgroupV2Config = cgroupMemoryConfig{
		usagePath:      "/sys/fs/cgroup/memory.current",
		limitPath:      "/sys/fs/cgroup/memory.max",
		statPath:       "/sys/fs/cgroup/memory.stat",
		statKey:        "inactive_file",
		version:        "v2",
		checkUnlimited: false,
	}
	cgroupV1Config = cgroupMemoryConfig{
		usagePath:      "/sys/fs/cgroup/memory/memory.usage_in_bytes",
		limitPath:      "/sys/fs/cgroup/memory/memory.limit_in_bytes",
		statPath:       "/sys/fs/cgroup/memory/memory.stat",
		statKey:        "total_inactive_file",
		version:        "v1",
		checkUnlimited: true,
	}
)

func readCgroupMemoryWithFS(fs FileSystem, config cgroupMemoryConfig) (SystemMemory, error) {
	_ = "STUB: not implemented"
	return *new(SystemMemory), nil
}

// Parse memory.stat to find reclaimable memory

// Default to 0 if unavailable

// Available = (Limit - Usage) + Reclaimable

// Only reclaimable memory is available

func readCgroupValueWithFS(fs FileSystem, path string, checkUnlimited bool) (uint64, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

// Check for "unlimited" (random huge number in V1)

func readCgroupStatWithFS(fs FileSystem, path string, key string) (uint64, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func parseMemInfo(r io.Reader) (SystemMemory, error) {
	_ = "STUB: not implemented"
	return *new(SystemMemory), nil
}

type memInfoFields struct {
	total             uint64
	available         uint64
	free              uint64
	cached            uint64
	memAvailableFound bool
}

func parseMemInfoFields(r io.Reader) (memInfoFields, error) {
	_ = "STUB: not implemented"
	return *new(memInfoFields), nil
}

func calculateAvailableMemory(fields memInfoFields) (uint64, error) {
	_ = "STUB: not implemented"
	return 0, nil
}
