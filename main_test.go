package main

import (
	"testing"

	"github.com/gloo-foo/cli/clitest"
)

func TestProgram(t *testing.T) {
	const stdin = "b\na\n"
	clitest.Check(t, program(), nil, []clitest.Case{
		{Args: []string{"-n2"}, Stdin: stdin, Stdout: "y\ny\n"},
		{Args: []string{"-n1", "a", "b"}, Stdin: stdin, Stdout: "a b\n"},
		{Args: []string{"-n1", "--", "-x"}, Stdin: stdin, Stdout: "-x\n"},
		{Args: []string{"-n", "-1"}, Stdin: stdin, Stderr: "negative", Status: 1},
	})
}

func TestMain_Version(t *testing.T) { clitest.CheckMain(t, main) }
