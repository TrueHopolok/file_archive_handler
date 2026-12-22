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
	return "<archive> <name> [compact]"
}

func (c DeleteCommand) Description() string {
	return `Given archive removes given entry from the archive.

By default the compact operation may be performed if dead space
that occupies the archive reached above 50%.
This behavior can be changed by providing extra flag.

The [compact] is optional flag that can be passed into the command.
Flags are:
	--compact: force compact operation to happen after insertion happens;
	--fast: force compact operation to be skipped after insertion happens;`
}

func (c DeleteCommand) Execute() {
	logger := slog.With("cmd", os.Args[1])

	if err := cmdutil.AssertArgsRange(2, 3); err != nil {
		logger.Warn("invalid args amount", "err", err)
		cmdutil.InvalidArgsAmount()
		return
	}

	compactFlag := core.CFlagAutomaticCompact
	if len(os.Args) == 5 {
		switch os.Args[4] {
		case "--compact":
			compactFlag = core.CFlagForceCompact
		case "--fast":
			compactFlag = core.CFlagForceFast
		default:
			logger.Warn("bad flag", "flag", os.Args[4])
			fmt.Printf(`Unrecognized [compact] flag
Run "fah help %s" for usage.`, os.Args[1])
			return
		}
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
		CompactFlag: compactFlag,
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
		"Successfully deleted the entry from the archive.\n archive: %s\n entry: %s",
		archivePath,
		entryName,
	)

	cmdutil.HandleDeadSpace(deadRate)
}
