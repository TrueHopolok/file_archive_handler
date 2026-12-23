package cmdutil

import (
	"flag"
	"fmt"
	"os"
)

func InvalidCompactFlagCombo() {
	fmt.Printf(`Too many compact flags were given
Run "fah help %s" for usage.`, os.Args[1])
}

func InvalidFlags() {
	const InvalidFlags = `fah %s: invalid flags or values were given
Run "fah help %s" for usage.`
	fmt.Printf(InvalidFlags, os.Args[1], os.Args[1])
}

func ParseMixed(fs *flag.FlagSet, args []string) ([]string, error) {
	var positional []string
	for {
		if err := fs.Parse(args); err != nil {
			return nil, err
		}
		if fs.NArg() == 0 {
			return positional, nil
		}
		positional = append(positional, fs.Arg(0))
		args = fs.Args()[1:]
	}
}
