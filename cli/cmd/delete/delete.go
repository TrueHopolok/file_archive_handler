package delete

import (
	"fah/cli/cmdutil"
	"fah/core"
	"fmt"
	"log/slog"
	"os"
)

type DeleteCommand struct{}

func (c DeleteCommand) Name() string {
	return "delete"
}

func (c DeleteCommand) Aliases() []string {
	return []string{
		"delete",
		"remove",
		"rm",
	}
}

func (c DeleteCommand) Brief() string {
	return "removes entry from the archive"
}

func (c DeleteCommand) Usage() string {
	return "<archive> <name>"
}

func (c DeleteCommand) Description() string {
	return `Given archive removes given entry from the archive.`
}

func (c DeleteCommand) Execute() {
	logger := slog.With("cmd", os.Args[1])

	if err := cmdutil.AssertArgsAmount(2); err != nil {
		logger.Warn("invalid args amount", "err", err)
		cmdutil.InvalidArgsAmount()
		return
	}

	archivePath := os.Args[2]
	archive, err := core.Open(archivePath)
	if cmdutil.CheckFileOpen(logger, "archive", true, err) {
		return
	}
	defer func() {
		cmdutil.CheckFileClose(logger, "archive", archive.Close())
	}()

	entryName := os.Args[3]
	if err := core.Delete(archive, entryName); err != nil {
		logger.Error("failed deletion", "err", err)
		fmt.Printf("Failed entry deletion.\nerror: %s", err)
		return
	}
}
