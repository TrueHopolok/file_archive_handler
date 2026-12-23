package list

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/TrueHopolok/fah/cli/cmdutil"
	"github.com/TrueHopolok/fah/core"
)

type ListCommand struct{}

func (c ListCommand) Name() string {
	return "list"
}

func (c ListCommand) Aliases() []string {
	return []string{
		"list",
		"all",
	}
}

func (c ListCommand) ArgsAmount() int {
	return 1
}

func (c ListCommand) Brief() string {
	return "prints all entries in the archive"
}

func (c ListCommand) Usage() string {
	return "<archive>"
}

func (c ListCommand) Description() string {
	return `Given archive prints all entries that exist in the archive.`
}

func (c ListCommand) Execute() {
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

	entries, err := archive.List()
	if err != nil {
		logger.Error("failed list", "err", err)
		fmt.Printf("Failed to list all.\nerror: %s", err)
		return
	}

	if len(entries) == 0 {
		fmt.Printf("No entries found in the archive.\narchive: %s", archivePath)
		return
	}

	fmt.Printf("Found %d entries in the archive.\narchive: %s\nentries:", len(entries), archivePath)
	for _, entry := range entries {
		fmt.Printf("\n %s", entry)
	}
}
