package main

import (
	"fah/cli/cmd"
	"fah/cli/cmd/health"
	"fah/cli/cmd/version"
)

// CommandList is entire list of commands that currently available in the CLI.
var CommandList = []cmd.Command{
	// Special command, ignored in OriginalCommandNames
	HelpCommand{},

	// Normal commands
	version.VersionCommand{},
	health.HealthCommand{},
}

// NameToCommand is map between all names and alliases to command structure.
//
// Filled on init run.
var NameToCommand = map[string]cmd.Command{}

// OriginalCommandNames stores all original names for each command currently on CommandList.
// Its alphabetically sorted to be used in help command.
//
// Welcome and help commands are ignored in the slice.
//
// Filled on init run.
var OriginalCommandNames = []string{}

func init() {
	var helpOriginalName = HelpCommand{}.Name()

	for _, command := range CommandList {
		originalName := command.Name()

		if originalName != helpOriginalName {
			OriginalCommandNames = append(OriginalCommandNames, originalName)
		}

		for _, name := range command.Aliases() {
			if _, collision := NameToCommand[name]; collision {
				panic("collision happened in cmd list")
			}
			NameToCommand[name] = command
		}
	}
}
