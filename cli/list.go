package main

import (
	"fah/cli/cmd"
	"fah/cli/cmd/health"
	"fah/cli/cmd/version"
	"fah/cli/cmd/welcome"
)

var NameToCommand = map[string]cmd.Command{
	"":        welcome.WelcomeCommand{},
	"version": version.VersionCommand{},
	"health":  health.HealthCommand{},
}
