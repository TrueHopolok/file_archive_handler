package extract

import (
	"errors"
	"fmt"
	"log/slog"
	"os"

	"github.com/TrueHopolok/fah/cli/cmdutil"
	"github.com/TrueHopolok/fah/core"
)

type ExtractCommand struct{}

func (c ExtractCommand) Name() string {
	return "extract"
}

func (c ExtractCommand) Aliases() []string {
	return []string{
		"extract",
		"get",
	}
}

func (c ExtractCommand) ArgsAmount() int {
	return 3
}

func (c ExtractCommand) Brief() string {
	return "extracts given entry into new file"
}

func (c ExtractCommand) Usage() string {
	return "<archive> <name> <file>"
}

func (c ExtractCommand) Description() string {
	return `Given the archive and entry name extracts the file stored under that entry name.
The extracted file saved to the given file path.

Extract from <archive> what <name> to where <file>.`
}

func (c ExtractCommand) Execute() {
	logger := slog.With("cmd", os.Args[1])

	cmdutil.AssertMinimumOSArgsAmount(logger, c)
	args := os.Args[2:]
	cmdutil.AssertArgsAmount(logger, c, args)

	archivePath := args[0]
	archive, err := core.Open(archivePath)
	cmdutil.AssertFileOpen(logger, "archive", true, err)
	defer func() {
		cmdutil.AssertFileClose(logger, "archive", archive.Close())
	}()
	logger = logger.With("archive", archivePath)

	filePath := args[2]
	file, err := os.OpenFile(filePath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0664)
	cmdutil.AssertFileOpen(logger, "output file", true, err)
	defer func() {
		err := file.Close()
		if errors.Is(err, os.ErrClosed) {
			return
		}
		cmdutil.AssertFileClose(logger, "output file", err)
	}()
	logger = logger.With("file", filePath)

	entryName := args[1]
	logger = logger.With("name", entryName)

	if err := archive.Extract(file, entryName); err != nil {
		if errors.Is(err, core.ErrorNotFound) {
			logger.Warn("failed extraction", "err", err)
		} else {
			logger.Error("failed extraction", "err", err)
		}
		fmt.Printf("Failed extraction.\nerror: %s", err)
		if err := file.Close(); err != nil {
			logger.Error("closing file failed", "err", err)
		}
		if err := os.Remove(filePath); err != nil {
			logger.Error("closing file failed", "err", err)
		}
		os.Exit(1)
	}
	fmt.Printf(
		"Successfully extracted entry from the archive.\n archive: %s\n file: %s\n entry: %s",
		archivePath,
		filePath,
		entryName,
	)
}
