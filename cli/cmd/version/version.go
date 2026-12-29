package version

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/TrueHopolok/fah/build"
	"github.com/TrueHopolok/fah/cli/cmdutil"
)

type VersionCommand struct{}

func (c VersionCommand) Name() string {
	return "version"
}

func (c VersionCommand) Aliases() []string {
	return []string{
		"version",
		"ver",
	}
}

func (c VersionCommand) ArgsAmount() int {
	return 0
}

func (c VersionCommand) Brief() string {
	return "print FAH version"
}

func (c VersionCommand) Usage() string {
	return ""
}

func (c VersionCommand) Description() string {
	return `Version prints the version the executable has.`
}

func (c VersionCommand) Execute() {
	logger := slog.With("cmd", os.Args[1])
	cmdutil.AssertMinimumOSArgsAmount(logger, c)
	cmdutil.AssertArgsAmount(logger, c, os.Args[2:])
	fmt.Printf(
		"global-version: %-7s\n   cli-version: %-7s\n  core-version: %-7s",
		build.GlobalVersion,
		build.CliVersion,
		build.CoreVersion,
	)
}
