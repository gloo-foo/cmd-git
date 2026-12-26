// Package command provides git, which runs the program git as a part of a pipeline.
package command

import (
	gloo "github.com/gloo-foo/framework"
	"github.com/gloo-foo/framework/patterns"
)

// GitArg is an argument of git.
type GitArg string

// Git runs git with the given arguments. The input of Git is the standard input
// of git, and the standard output of git is the output of Git. The program gets
// each argument as it is. [patterns.Subprocess] defines the errors.
func Git(args ...GitArg) gloo.Command[[]byte, []byte] {
	return patterns.Subprocess(patterns.Process{Name: "git", Args: patterns.Strings[patterns.ProcessArg](args)})
}
