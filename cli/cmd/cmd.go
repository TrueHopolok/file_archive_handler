package cmd

type Command interface {
	Execute()
	Usage() string
}
