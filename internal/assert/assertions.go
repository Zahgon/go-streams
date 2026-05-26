package assert

import (
	"testing"
)

// Equal verifies equality of two objects.
func Equal[T any](t *testing.T, a, b T) { _ = "STUB: not implemented"; return }

// NotEqual verifies objects are not equal.
func NotEqual[T any](t *testing.T, a T, b T) { _ = "STUB: not implemented"; return }

// ErrorContains checks whether the given error contains the specified string.
func ErrorContains(t *testing.T, err error, str string) { _ = "STUB: not implemented"; return }

// Panics checks whether the given function panics.
func Panics(t *testing.T, f func()) { _ = "STUB: not implemented"; return }

// InDelta checks whether two float64 values are within a given delta of each other.
func InDelta(t *testing.T, expected, actual, delta float64) { _ = "STUB: not implemented"; return }
