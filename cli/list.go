package main

import (
	"fah/cli/cmd"
	"fah/cli/cmd/add"
	"fah/cli/cmd/compact"
	"fah/cli/cmd/create"
	"fah/cli/cmd/delete"
	"fah/cli/cmd/extract"
	"fah/cli/cmd/list"
	"fah/cli/cmd/version"
	"fah/cli/search"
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
