// Package alias provides unprefixed names for the while command.
//
//	import while "github.com/gloo-foo/cmd-while/alias"
//	while.While(body)
package alias

import (
	gloo "github.com/gloo-foo/framework"

	command "github.com/gloo-foo/cmd-while"
)

// Body is the function that [While] runs for each line.
type Body = command.Body

// While runs body for each line; see the command package.
func While(body Body) gloo.Command[[]byte, []byte] { return command.While(body) }
