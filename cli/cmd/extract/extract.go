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

	if !cmdutil.AssertMinimumOSArgsAmount(logger, c) {
		return
	}
	args := os.Args[2:]
	if !cmdutil.AssertArgsAmount(logger, c, args) {
		return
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

	filePath := args[4]
	file, err := os.OpenFile(filePath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0664)
	if cmdutil.CheckFileOpen(logger, "output file", true, err) {
		return
	}
	defer func() {
		cmdutil.CheckFileClose(logger, "output file", file.Close())
	}()
	logger = logger.With("file", filePath)

	entryName := args[3]
	logger = logger.With("name", entryName)

	if err := archive.Extract(file, entryName); err != nil {
		if errors.Is(err, core.ErrorNotFound) {
			logger.Warn("failed extraction", "err", err)
		} else {
			logger.Error("failed extraction", "err", err)
		}
		fmt.Printf("Failed extraction.\nerror: %s", err)
		return
	}
	fmt.Printf(
		"Successfully extracted entry from the archive.\n archive: %s\n file: %s\n entry: %s",
		archivePath,
		filePath,
		entryName,
	)
}
