// Package program describes the program yup-yes, which repeats a line.
package program

import (
	"strings"

	"github.com/gloo-foo/cli"
	command "github.com/gloo-foo/cmd-yes"
)

const synopsis = `yes [OPTION]... [STRING]...

Repeatedly output a line with all specified STRING(s), or 'y'.`

// New returns the description of the program.
func New() cli.Program[command.Settings] {
	return cli.Program[command.Settings]{
		Name:     "yes",
		Summary:  "output a string repeatedly until killed",
		Synopsis: synopsis,
		Build:    build,
		Flags: []cli.Flag[command.Settings]{
			cli.Int[command.YesCount]("count", "n", "output COUNT lines instead of repeating forever"),
		},
	}
}

// build repeats the operands.
func build(inv cli.Invocation[command.Settings]) (cli.Source, cli.Command, error) {
	options := inv.Options
	if len(inv.Operands) > 0 {
		options = append(options, command.YesText(strings.Join(inv.Operands, " ")))
	}
	return command.Yes(options...), nil, nil
}
