// Command yup-yes repeats a line.
package main

import (
	"strings"

	"github.com/gloo-foo/cli"
	command "github.com/gloo-foo/cmd-yes"
)

// version is the version of the program. The release sets it with the linker flag
// -X main.version.
var version = "dev"

const synopsis = `yes [OPTION]... [STRING]...

Repeatedly output a line with all specified STRING(s), or 'y'.`

func program() cli.Program[command.Settings] {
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

func main() { cli.Main(program(), version, cli.ThisProcess()) }
