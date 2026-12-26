package alias_test

import (
	"testing"

	"github.com/gloo-foo/testable"

	git "github.com/gloo-foo/cmd-git/alias"
)

func TestAlias(t *testing.T) {
	got, err := testable.Test(git.Git("hash-object", "--stdin"), "hello\n")
	if want := "ce013625030ba8dba906f756967f9e9ca394464a\n"; err != nil || got != want {
		t.Errorf("got %q, %v, want %q", got, err, want)
	}
}
