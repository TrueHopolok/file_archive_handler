package add

import (
	"errors"
	"fmt"
	"log/slog"
	"os"

	"github.com/TrueHopolok/fah/cli/cmdutil"
	"github.com/TrueHopolok/fah/core"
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
	return "<archive> <file> <name> [compact]"
}

func (c AddCommand) Description() string {
	return `Given the archive and file paths,
adds file as entry into the archive with given name
as entry identifier.

By default the compact operation may be performed if dead space
that occupies the archive reached above 50%.
This behavior can be changed by providing extra flag.

The [compact] is optional flag that can be passed into the command.
Flags are:
	--compact: force compact operation to happen after insertion happens;
	--fast: force compact operation to be skipped after insertion happens;

Insert into <archive> what <file> under which <name>.`
}

func (c AddCommand) Execute() {
	logger := slog.With("cmd", os.Args[1])

	if err := cmdutil.AssertArgsRange(3, 4); err != nil {
		logger.Warn("invalid args amount", "err", err)
		cmdutil.InvalidArgsAmount()
		return
	}

	compactFlag := core.CFlagAutomaticCompact
	if len(os.Args) == 6 {
		switch os.Args[5] {
		case "--compact":
			compactFlag = core.CFlagForceCompact
		case "--fast":
			compactFlag = core.CFlagForceFast
		default:
			logger.Warn("bad flag", "flag", os.Args[5])
			fmt.Printf(`Unrecognized [compact] flag
Run "fah help %s" for usage.`, os.Args[1])
			return
		}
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

	deadRate, err := archive.Add(core.AddEntryOptions{
		FileStream:  file,
		EntryName:   entryName,
		FileName:    filePath,
		CompactFlag: compactFlag,
	})
	if err != nil {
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

	cmdutil.HandleDeadSpace(deadRate)
}
