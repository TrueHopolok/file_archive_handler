package add

import (
	"errors"
	"flag"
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

func (c AddCommand) ArgsAmount() int {
	return 2
}

func (c AddCommand) Brief() string {
	return "adds given file into the archive"
}

func (c AddCommand) Usage() string {
	return "<archive> <file>"
}

func (c AddCommand) Description() string {
	return `Given the archive and file paths,
adds file as entry into the archive with given file name
as entry identifier.

Optional flags:
	--name: specify under which name entry will be stored
	--fast: skips compact operation (exclude --compact)
	--compact: forces compact operation (exclude --fast)

For more info about compact operation use "fah help compact".

Insert into <archive> what <file>.`
}

func (c AddCommand) Execute() {
	logger := slog.With("cmd", os.Args[1])

	// Parse all arguments and parameters
	if !cmdutil.AssertMinimumOSArgsAmount(logger, c) {
		return
	}
	fs := flag.NewFlagSet("", flag.ContinueOnError)
	fsFast := fs.Bool("fast", false, "force compact operation to be skipped after insertion happens")
	fsCompact := fs.Bool("compact", false, "force compact operation to happen after insertion happens")
	nameFlag := fs.String("name", "", "name which entry will be store, by default it is given file name")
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

	// Get archive
	archivePath := args[0]
	archive, err := core.Open(archivePath)
	if cmdutil.CheckFileOpen(logger, archivePath, true, err) {
		return
	}
	defer func() {
		cmdutil.CheckFileClose(logger, archivePath, archive.Close())
	}()
	logger = logger.With("archive", archivePath)

	// Get file
	filePath := args[1]
	file, err := os.Open(filePath)
	if cmdutil.CheckFileOpen(logger, "entry file", true, err) {
		return
	}
	defer func() {
		cmdutil.CheckFileClose(logger, "entry file", file.Close())
	}()
	logger = logger.With("file", filePath)

	// Get name if it was given
	entryName := filePath
	if *nameFlag != "" {
		entryName = *nameFlag
	}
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
