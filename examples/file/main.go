package main

import (
	ext "github.com/reugn/go-streams/extension"
	"github.com/reugn/go-streams/flow"
)

func main() {
	source := ext.NewFileSource("in.txt")
	reverseMapFlow := flow.NewMap(reverseString, 1)
	newLineMapFlow := flow.NewMap(addNewLine, 1)
	sink := ext.NewFileSink("out.txt")

	source.
		Via(reverseMapFlow).
		Via(newLineMapFlow).
		To(sink)
}

func reverseString(s string) string { _ = "STUB: not implemented"; return "" }

func addNewLine(s string) string { _ = "STUB: not implemented"; return "" }
