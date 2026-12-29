package compact

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/TrueHopolok/fah/cli/cmdutil"
	"github.com/TrueHopolok/fah/core"
)

type CompactCommand struct{}

func (c CompactCommand) Name() string {
	return "compact"
}

func (c CompactCommand) Aliases() []string {
	return []string{
		"compact",
		"pack",
	}
}

func (c CompactCommand) ArgsAmount() int {
	return 1
}

func (c CompactCommand) Brief() string {
	return "remove dead space from the archive"
}

func (c CompactCommand) Usage() string {
	return "<archive>"
}

func (c CompactCommand) Description() string {
	return `Given the archive path compacts its contents by
removing all dead space from the archive.

Important to note, compact operation may happen automatically after
insertion and / or deletion operations if dead space rate grows beyond 50%.

This is made, so on average operations are fast, but sometimes to reduce required space,
they might require a bit of extra time.`
}

func (c CompactCommand) Execute() {
	logger := slog.With("cmd", os.Args[1])

	cmdutil.AssertMinimumOSArgsAmount(logger, c)
	args := os.Args[2:]
	cmdutil.AssertArgsAmount(logger, c, args)

	archivePath := args[0]
	archive, err := core.Open(archivePath)
	cmdutil.AssertFileOpen(logger, archivePath, true, err)
	defer func() {
		cmdutil.AssertFileClose(logger, archivePath, archive.Close())
	}()
	logger = logger.With("archive", archivePath)

	if err = archive.Compact(); err != nil {
		logger.Error("failed compacting", "err", err)
		fmt.Printf("Failed compacting the archive.\nerror: %s", err)
		os.Exit(1)
	}

	fmt.Printf("Successfully compacted the archive: %s", archivePath)
}
