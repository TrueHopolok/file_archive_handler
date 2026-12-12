package search

import (
	"fah/cli/cmdutil"
	"fah/core"
	"fmt"
	"log/slog"
	"os"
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

	if err := cmdutil.AssertArgsAmount(2); err != nil {
		logger.Warn("invalid args amount", "err", err)
		cmdutil.InvalidArgsAmount()
		return
	}

	archivePath := os.Args[2]
	archive, err := core.Open(archivePath)
	if cmdutil.CheckFileOpen(logger, "archive", true, err) {
		return
	}
	defer func() {
		cmdutil.CheckFileClose(logger, "archive", archive.Close())
	}()

	query := os.Args[3]
	if err := core.Search(archive, os.Stdout, query); err != nil {
		logger.Error("failed search", "query", query, "err", err)
		fmt.Printf("Failed search.\nerror: %s", err)
		return
	}
}
