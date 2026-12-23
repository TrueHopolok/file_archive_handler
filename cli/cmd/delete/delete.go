package delete

import (
	"errors"
	"flag"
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

func (c DeleteCommand) ArgsAmount() int {
	return 2
}

func (c DeleteCommand) Brief() string {
	return "removes entry from the archive"
}

func (c DeleteCommand) Usage() string {
	return "<archive> <name>"
}

func (c DeleteCommand) Description() string {
	return `Given archive removes given entry from the archive.

Optional flags:
	--fast: skips compact operation (exclude --compact)
	--compact: forces compact operation (exclude --fast)

For more info about compact operation use "fah help compact".

Remove from <archive> entry under <name> name.`
}

func (c DeleteCommand) Execute() {
	logger := slog.With("cmd", os.Args[1])

	if !cmdutil.AssertMinimumOSArgsAmount(logger, c) {
		return
	}
	fs := flag.NewFlagSet("", flag.ContinueOnError)
	fsFast := fs.Bool("fast", false, "force compact operation to happen after insertion happens")
	fsCompact := fs.Bool("compact", false, "force compact operation to be skipped after insertion happens")
	args, err := cmdutil.ParseMixed(fs, os.Args[2:])
	if err != nil {
		logger.Warn("invalid flags", "err", err)
		cmdutil.InvalidFlags()
		return
	}
	if !cmdutil.AssertArgsAmount(logger, c, args) {
		return
	}

	// Determine compact flag value
	compactFlag := core.CFlagAutomaticCompact
	if *fsFast && *fsCompact {
		logger.Warn("too many compact flags")
		cmdutil.InvalidCompactFlagCombo()
		return
	} else if *fsFast {
		compactFlag = core.CFlagForceFast
	} else if *fsCompact {
		compactFlag = core.CFlagForceCompact
	}

	archivePath := args[0]
	archive, err := core.Open(archivePath)
	if cmdutil.CheckFileOpen(logger, "archive", true, err) {
		return
	}
	defer func() {
		cmdutil.CheckFileClose(logger, "archive", archive.Close())
	}()
	logger = logger.With("archive", archivePath)

	entryName := args[1]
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
