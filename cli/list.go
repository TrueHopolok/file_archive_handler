package main

import (
	"github.com/TrueHopolok/fah/cli/cmd"
	"github.com/TrueHopolok/fah/cli/cmd/add"
	"github.com/TrueHopolok/fah/cli/cmd/compact"
	"github.com/TrueHopolok/fah/cli/cmd/create"
	"github.com/TrueHopolok/fah/cli/cmd/delete"
	"github.com/TrueHopolok/fah/cli/cmd/extract"
	"github.com/TrueHopolok/fah/cli/cmd/list"
	"github.com/TrueHopolok/fah/cli/cmd/search"
	"github.com/TrueHopolok/fah/cli/cmd/version"
)

// CommandList is entire list of commands that currently available in the CLI.
var CommandList = []cmd.Command{
	// Special command, ignored in OriginalCommandNames
	HelpCommand{},

	// Normal commands
	add.AddCommand{},
	compact.CompactCommand{},
	create.CreateCommand{},
	delete.DeleteCommand{},
	extract.ExtractCommand{},
	list.ListCommand{},
	search.SearchCommand{},
	version.VersionCommand{},
}

// NameToCommand is map between all names and aliases to command structure.
//
// Filled on init run.
var NameToCommand = map[string]cmd.Command{}

func init() {
	for _, command := range CommandList {
		for _, name := range command.Aliases() {
			if _, collision := NameToCommand[name]; collision {
				panic("collision happened in cmd list")
			}
			NameToCommand[name] = command
		}
	}
}
