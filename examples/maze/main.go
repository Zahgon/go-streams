package main

import (
	"strings"
	"time"

	ext "github.com/reugn/go-streams/extension"
	"github.com/reugn/go-streams/flow"
)

type Move int

const (
	left Move = iota
	right
)

const (
	mazeLength  = 10
	movesNumber = 20
)

var maze = strings.Repeat("-", mazeLength)

// Simulate walking through a maze.
func main() {
	source := ext.NewChanSource(moveChan(500*time.Millisecond, movesNumber))
	positionFlow := flow.NewFold(mazeLength/2, move)
	formatFlow := flow.NewMap(format, 1)
	sink := ext.NewStdoutSink()

	source.
		Via(positionFlow).
		Via(formatFlow).
		To(sink)
}

// move calculates the next position given the current position and a Move.
// If the move is invalid (out of bounds), the original position is returned.
func move(m Move, pos int) int { _ = "STUB: not implemented"; return 0 }

// format marks the position with an X.
func format(pos int) string { _ = "STUB: not implemented"; return "" }

// moveChan creates a channel that emits n random moves at the specified interval.
func moveChan(interval time.Duration, n int) chan any { _ = "STUB: not implemented"; return nil }

// generate a sequence of moves

// send the next move

// generateRandomMoves creates a random sequence of moves with length n.
func generateRandomMoves(n int) []Move { _ = "STUB: not implemented"; return nil }

//nolint:gosec
