package main

import (
	"fmt"
	"log/slog"
	"os"
	"sort"

	"github.com/TrueHopolok/fah/cli/cmdutil"
)

type HelpCommand struct{}

// Name is "help" only, because it is a help command.
func (c HelpCommand) Name() string {
	return "help"
}

// Aliases stores only "help".
func (c HelpCommand) Aliases() []string {
	return []string{
		"help",
		"",
	}
}

func (c HelpCommand) ArgsAmount() int {
	return 1
}

// Brief ignored in help command.
func (c HelpCommand) Brief() string {
	return ""
}

// Usage ignored in help command.
func (c HelpCommand) Usage() string {
	return ""
}

// Description ignored in help command.
func (c HelpCommand) Description() string {
	return ""
}

func (c HelpCommand) Execute() {
	if len(os.Args) <= 2 {
		c.executeGeneralHelp()
	} else {
		c.executeSpecificHelp()
	}
}

func (c HelpCommand) executeGeneralHelp() {
	const HeaderText = `File Archive Handler CLI

Tool to combine compression and searching algorithms into portable archives.

Usage:
	fah <command> [arguments]

The commands are:`
	fmt.Print(HeaderText)

	longestName := 1
	originalCommandNames := []string{}
	helpOriginalName := HelpCommand{}.Name()

	for _, command := range CommandList {
		name := command.Name()
		if name == helpOriginalName { // exclusion
			continue
		}
		if longestName < len(name) {
			longestName = len(name)
		}
		originalCommandNames = append(originalCommandNames, name)
	}

	sort.Strings(originalCommandNames)

	for _, name := range originalCommandNames {
		fmt.Printf("\n\t%-*s  %s", longestName, name, NameToCommand[name].Brief())
	}

	const FooterText = "\n\nRun \"fah help <command>\" for usage of specific command."
	fmt.Print(FooterText)
}

func (c HelpCommand) executeSpecificHelp() {
	logger := slog.With("cmd", os.Args[1])

	if !cmdutil.AssertMinimumOSArgsAmount(logger, c) {
		return
	}
	args := os.Args[2:]
	if !cmdutil.AssertArgsAmount(logger, c, args) {
		return
	}

	name := args[0]
	command, found := NameToCommand[name]
	if !found || command.Name() == "help" { // exclusion
		slog.Warn("unknown command", "cmd", name)
		const UnknownCommandText = `fah help %s: is unknown command
Run "fah help" for command list.`
		fmt.Printf(UnknownCommandText, name)
		return
	}

	const SpecificText = "aliases: %v\nusage: fah %s %s\n\n%s"
	fmt.Printf(SpecificText, command.Aliases(), command.Name(), command.Usage(), command.Description())
}
