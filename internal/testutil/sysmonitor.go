package testutil

import (
	"io/fs"
)

// MockFileSystem implements sysmonitor.FileSystem for testing.
// It provides an in-memory file system for testing file operations.
type MockFileSystem struct {
	Files    map[string][]byte
	OpenErrs map[string]error
}

func (m *MockFileSystem) ReadFile(name string) ([]byte, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (m *MockFileSystem) Open(name string) (fs.File, error) {
	_ = "STUB: not implemented"
	return *new(fs.File), nil
}

// mockFile implements fs.File for testing.
type mockFile struct {
	content []byte
	pos     int
}

func (f *mockFile) Read(p []byte) (n int, err error) { _ = "STUB: not implemented"; return 0, nil }

func (f *mockFile) Close() error { _ = "STUB: not implemented"; return nil }

func (f *mockFile) Stat() (fs.FileInfo, error) {
	_ = "STUB: not implemented"
	return *new(fs.FileInfo), nil
}
