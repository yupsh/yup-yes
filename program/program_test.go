package program_test

import (
	"testing"

	"github.com/gloo-foo/cli/clitest"

	"github.com/yupsh/yup-yes/program"
)

func TestProgram(t *testing.T) {
	const stdin = "b\na\n"
	clitest.Check(t, program.New(), nil, []clitest.Case{
		{Args: []string{"-n2"}, Stdin: stdin, Stdout: "y\ny\n"},
		{Args: []string{"-n1", "a", "b"}, Stdin: stdin, Stdout: "a b\n"},
		{Args: []string{"-n1", "--", "-x"}, Stdin: stdin, Stdout: "-x\n"},
		{Args: []string{"-n", "-1"}, Stdin: stdin, Stderr: "negative", Status: 1},
	})
}
