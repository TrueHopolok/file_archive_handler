package search

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/TrueHopolok/fah/cli/cmdutil"
	"github.com/TrueHopolok/fah/core"
)

type SearchCommand struct{}

func (c SearchCommand) Name() string {
	return "search"
}

func (c SearchCommand) Aliases() []string {
	return []string{
		"search",
		"find",
	}
}

func (c SearchCommand) ArgsAmount() int {
	return 2
}

func (c SearchCommand) Brief() string {
	return "searches entries that satisfy the query"
}

func (c SearchCommand) Usage() string {
	return "<archive> <query>"
}

func (c SearchCommand) Description() string {
	return `Given archive and query, searches all entries in the archive,
that satisfy given query.`
}

func (c SearchCommand) Execute() {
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

	query := args[1]
	logger = logger.With("query", query)

	entries, err := archive.Search(query)
	if err != nil {
		logger.Error("failed search", "err", err)
		fmt.Printf("Failed search.\nerror: %s", err)
		return
	}

	if len(entries) == 0 {
		fmt.Printf("No entries for given query were found in the archive.\narchive: %s\nquery: %s", archivePath, query)
		return
	}

	fmt.Printf("Found %d entries for given query in the archive.\narchive: %s\nquery: %s\nentries:", len(entries), archivePath, query)
	for _, entry := range entries {
		fmt.Printf("\n %s", entry)
	}
}
