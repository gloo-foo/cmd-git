package git_test

import (
	"os"

	gloo "github.com/gloo-foo/framework"

	git "github.com/gloo-foo/cmd-git/alias"
)

func ExampleGit() {
	// echo hello | git hash-object --stdin
	in := gloo.SliceSource([][]byte{[]byte("hello")})
	if _, err := gloo.Run(in, gloo.ByteWriteTo(os.Stdout), git.Git("hash-object", "--stdin")); err != nil {
		panic(err)
	}
	// Output:
	// ce013625030ba8dba906f756967f9e9ca394464a
}
