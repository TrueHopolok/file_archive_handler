package version

import (
	"fah/build"
	"fah/cli/cmdutil"
	"fmt"
	"log/slog"
)

type VersionCommand struct{}

func (c VersionCommand) Execute() {
	logger := slog.With("cmd", "version")

	if err := cmdutil.AssertArgsAmount(0); err != nil {
		logger.Warn("invalid args amount", "err", err)
		// todo: add invalid arg amount + usage
		return
	}

	fmt.Printf("cli-version: %s\ncore-version: %s\n", build.CliVersion, build.CoreVersion)
}

func (c VersionCommand) Usage() string {
	return ""
}
