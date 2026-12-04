package health

import (
	"fah/cli/cmdutil"
	"log/slog"
	"os"
)

type HealthCommand struct{}

func (c HealthCommand) Name() string {
	return "health"
}

func (c HealthCommand) Aliases() []string {
	return []string{
		"health",
	}
}

func (c HealthCommand) Brief() string {
	return "checks if archive is healthly"
}

func (c HealthCommand) Usage() string {
	return "<archive>"
}

func (c HealthCommand) Description() string {
	return `Checks whether or not archive on given file path is healthly.
Meaning it can be read.`
}

func (c HealthCommand) Execute() {
	logger := slog.With("cmd", os.Args[1])

	if err := cmdutil.AssertArgsAmount(1); err != nil {
		logger.Warn("invalid args amount", "err", err)
		cmdutil.InvalidArgsAmount()
		return
	}

	// todo: open archive and check it health
}
