package add

import (
	"errors"
	"fah/cli/cmdutil"
	"fah/core"
	"fmt"
	"log/slog"
	"os"
	"strings"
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
as entry identifier.

Insert into <archive> what <file> under which <name>.`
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
	if cmdutil.CheckFileOpen(logger, archivePath, true, err) {
		return
	}
	defer func() {
		cmdutil.CheckFileClose(logger, archivePath, archive.Close())
	}()
	logger = logger.With("archive", archivePath)

	filePath := os.Args[3]
	file, err := os.Open(filePath)
	if cmdutil.CheckFileOpen(logger, "entry file", true, err) {
		return
	}
	defer func() {
		cmdutil.CheckFileClose(logger, "entry file", file.Close())
	}()
	logger = logger.With("file", filePath)

	entryName := os.Args[4]
	logger = logger.With("name", entryName)

	filePathParts := strings.Split(filePath, ".")
	fileExtension := ""
	if len(filePathParts) > 1 {
		fileExtension = filePathParts[len(filePathParts)-1]
	}
	if err := archive.Add(core.EntryOptions{
		File:      file,
		Name:      entryName,
		Extension: fileExtension,
	}); err != nil {
		if errors.Is(err, core.ErrorAlreadyExist) {
			logger.Warn("failed insertion", "err", err)
		} else {
			logger.Error("failed insertion", "err", err)
		}
		fmt.Printf("Failed insertion.\nerror: %s", err)
		return
	}
	fmt.Printf(
		"Successfully inserted new entry into archive.\n archive: %s\n file: %s\n entry: %s",
		archivePath,
		filePath,
		entryName,
	)
}
