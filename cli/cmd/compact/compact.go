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

func (c CompactCommand) Brief() string {
	return "remove dead space from the archive"
}

func (c CompactCommand) Usage() string {
	return "<archive>"
}

func (c CompactCommand) Description() string {
	return `Given the archive path compacts its contents by
removing all dead space from the archive.`
}

func (c CompactCommand) Execute() {
	logger := slog.With("cmd", os.Args[1])

	if err := cmdutil.AssertArgsAmount(1); err != nil {
		logger.Warn("invalid args amount", "err", err)
		cmdutil.InvalidArgsAmount()
		return
	}

	archivePath := os.Args[2]
	archive, err := core.Open(archivePath)
	if cmdutil.CheckFileOpen(logger, archivePath, true, err) {
		return
	}
	defer func() {
		cmdutil.CheckFileClose(logger, archivePath, archive.Close())
	}()
	logger = logger.With("archive", archivePath)

	if err = archive.Compact(); err != nil {
		logger.Error("failed compacting", "err", err)
		fmt.Printf("Failed compacting the archive.\nerror: %s", err)
		return
	}

	fmt.Printf("Successfully compacted the archive: %s", archivePath)
}
