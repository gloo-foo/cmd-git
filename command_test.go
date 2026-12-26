package command_test

import (
	"errors"
	"testing"

	"github.com/gloo-foo/framework/patterns"
	"github.com/gloo-foo/testable"

	command "github.com/gloo-foo/cmd-git"
)

func TestGit(t *testing.T) {
	got, err := testable.Test(command.Git("hash-object", "--stdin"), "hello\n")
	if want := "ce013625030ba8dba906f756967f9e9ca394464a\n"; err != nil || got != want {
		t.Errorf("got %q, %v, want %q", got, err, want)
	}
}

func TestGit_ExitStatus(t *testing.T) {
	if _, err := testable.Test(command.Git("--no-such-option"), ""); !errors.Is(err, patterns.ErrSubprocess) {
		t.Errorf("got %v, want ErrSubprocess", err)
	}
}
