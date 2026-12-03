package health

import (
	"fah/cli/cmdutil"
	"log/slog"
)

type HealthCommand struct{}

func (c HealthCommand) Execute() {
	logger := slog.With("cmd", "health")

	if err := cmdutil.AssertArgsAmount(1); err != nil {
		logger.Warn("invalid args amount", "err", err)
		// todo: add invalid arg amount + usage
		return
	}

	// todo: open archive and check it health
}

func (c HealthCommand) Usage() string {
	return ""
}
