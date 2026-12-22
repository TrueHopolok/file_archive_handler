package delete

import (
	"errors"
	"fmt"
	"log/slog"
	"os"

	"github.com/TrueHopolok/fah/cli/cmdutil"
	"github.com/TrueHopolok/fah/core"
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
	logger = logger.With("archive", archivePath)

	entryName := os.Args[3]
	logger = logger.With("name", entryName)

	deadRate, err := archive.Delete(core.DeleteEntryOptions{
		EntryName:   entryName,
		CompactFlag: core.CFlagAutomaticCompact,
	})
	if err != nil {
		if errors.Is(err, core.ErrorNotFound) {
			logger.Warn("failed deletion", "err", err)
		} else {
			logger.Error("failed deletion", "err", err)
		}
		fmt.Printf("Failed entry deletion.\nerror: %s", err)
		return
	}
	fmt.Printf(
		"Successfully deleted the entry from the archive.\n archive: %s\n entry: %s\n DS: %2.3f%%",
		archivePath,
		entryName,
		deadRate*100,
	)
}
