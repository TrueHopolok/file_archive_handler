package cmd

type Command interface {
	// Name returns the original name this command responds to.
	Name() string

	// Aliases returns all possible names that command responds to.
	Aliases() []string

	// ArgsAmount returns amount of arguments command takes excluding flags.
	ArgsAmount() int

	// Brief returns a short description what this command does.
	// Used in `fah help`.
	Brief() string

	// Usage returns all params used by the command.
	// Used in `fah help <command>`
	Usage() string

	// Description returns full description what this command does.
	// Used in `fah help <command>`
	Description() string

	// Execute runs the given command
	Execute()
}
