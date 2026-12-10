package create

import (
	"fah/cli/cmdutil"
	"fah/core"
	"fmt"
	"log/slog"
	"os"
	"strings"
)

const DefaultArchiveFileExtension = "fah"

type CreateCommand struct{}

func (c CreateCommand) Name() string {
	return "create"
}

func (c CreateCommand) Aliases() []string {
	return []string{
		"create",
		"init",
	}
}

func (c CreateCommand) Brief() string {
	return "creates a new empty archive"
}

func (c CreateCommand) Usage() string {
	return "<archive>"
}

func (c CreateCommand) Description() string {
	return `Given the archive path, create a new file.
Fills it with default metadata. For it it be used by the system later.`
}

func (c CreateCommand) Execute() {
	logger := slog.With("cmd", os.Args[1])

	if err := cmdutil.AssertArgsAmount(1); err != nil {
		logger.Warn("invalid args amount", "err", err)
		cmdutil.InvalidArgsAmount()
		return
	}

	filePath := os.Args[2]
	fileParts := strings.Split(filePath, ".")
	if partsCount := len(fileParts); fileParts[partsCount-1] != DefaultArchiveFileExtension {
		filePath = filePath + "." + DefaultArchiveFileExtension
	}

	if err := core.Create(filePath); err != nil {
		if os.IsExist(err) {
			logger.Warn("creating archive failed", "err", err)
		} else {
			logger.Error("creating archive failed", "err", err)
		}
		cmdutil.FailedToCreate("archive", err)
		return
	}

	fmt.Printf("Successfully created: %s", filePath)
}
