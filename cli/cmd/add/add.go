package add

import (
	"fah/cli/cmdutil"
	"fah/core"
	"log/slog"
	"os"
)

type AddCommand struct{}

func (c AddCommand) Name() string {
	return "add"
}

func (c AddCommand) Aliases() []string {
	return []string{
		"add",
		"insert",
	}
}

func (c AddCommand) Brief() string {
	return "adds given file into the archive"
}

func (c AddCommand) Usage() string {
	return "<archive> <file> <name>"
}

func (c AddCommand) Description() string {
	return `Given the archive and file paths,
adds file as entry into the archive with given name
as entry identifier.`
}

func (c AddCommand) Execute() {
	logger := slog.With("cmd", os.Args[1])

	if err := cmdutil.AssertArgsAmount(3); err != nil {
		logger.Warn("invalid args amount", "err", err)
		cmdutil.InvalidArgsAmount()
		return
	}

	archivePath := os.Args[2]
	archive, err := core.Open(archivePath)
	if err != nil {
		if os.IsNotExist(err) {
			logger.Warn("opening archive failed", "err", err)
		} else {
			logger.Error("opening archive failed", "err", err)
		}
		cmdutil.FailedToOpen("archive", err)
		return
	}
	defer func() {
		if err := archive.Close(); err != nil {
			logger.Error("closing archive failed", "err", err)
			cmdutil.FailedToClose(err)
			os.Exit(0)
		}
	}()

	filePath := os.Args[3]
	file, err := os.Open(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			logger.Warn("opening entry file failed", "err", err)
		} else {
			logger.Error("opening entry file failed", "err", err)
		}
		cmdutil.FailedToOpen("entry file", err)
	}
	defer func() {
		if err := file.Close(); err != nil {
			logger.Error("closing entry file failed", "err", err)
			cmdutil.FailedToClose(err)
			os.Exit(0)
		}
	}()

	// entryName := os.Args[4]

	// TODO: finish command and mb add single function for all file opening errors
}
