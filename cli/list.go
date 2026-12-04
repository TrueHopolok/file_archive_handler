package main

import (
	"fah/cli/cmd"
	"fah/cli/cmd/health"
	"fah/cli/cmd/version"
	"fah/cli/cmd/welcome"
)

// CommandList is entire list of commands that currently available in the CLI.
var CommandList = []cmd.Command{
	welcome.WelcomeCommand{},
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
// Welcome command is ignored in the slice.
//
// Filled on init run.
var OriginalCommandNames = []string{}

func init() {
	for _, command := range CommandList {
		originalName := command.Name()
		if originalName != "" { // ignore welcome command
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
