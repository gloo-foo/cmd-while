// Package command provides while, which runs a function for each line.
package command

import (
	gloo "github.com/gloo-foo/framework"
	"github.com/gloo-foo/framework/patterns"
)

// Body is the function that [While] runs. It gets one line and returns the lines
// that take its place.
type Body func(line []byte) ([][]byte, error)

// While runs body for each line, as "while read line; do ...; done" does.
//
//   - W1: The output is the lines of each run, in the order of the input. A run can
//     return no lines.
//   - W2: Two runs do not overlap.
//   - W3: The error of a run takes the place of its lines. The next line has its run
//     if the consumer reads on.
func While(body Body) gloo.Command[[]byte, []byte] {
	return patterns.Expand(body)
}
