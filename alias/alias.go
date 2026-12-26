// Package alias provides the package name git for the git command.
//
//	import git "github.com/gloo-foo/cmd-git/alias"
//	git.Git("status", "--short")
package alias

import (
	gloo "github.com/gloo-foo/framework"

	command "github.com/gloo-foo/cmd-git"
)

// Arg is an argument of git.
type Arg = command.GitArg

// Git runs git; see the command package.
func Git(args ...Arg) gloo.Command[[]byte, []byte] { return command.Git(args...) }
