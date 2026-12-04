package cmd

type Command interface {
	// Name returns the original name this command responds to.
	Name() string

	// Aliases returns all possible names that command responds to.
	Aliases() []string

	// Brief returns a short description what this command does.
	// Used in `fah help`.
	Brief() string

	// Usage returns full description what this command does.
	// Used in `fah help <command>`
	Usage() string

	// Execute runs the given command
	Execute()
}
