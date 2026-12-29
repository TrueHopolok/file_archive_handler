package cmdutil

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/TrueHopolok/fah/cli/cmd"
)

type ArgsAmountError struct {
	want int
	got  int
}

func (err *ArgsAmountError) Error() string {
	if err.want < 0 {
		return "required amount cannot be negative"
	}
	if err.want != err.got {
		return fmt.Sprintf("invalid amount; want: %d; got: %d;", err.want, err.got)
	}
	return "no errors"
}

func (err *ArgsAmountError) Invalid() bool {
	return err.want < 0 || err.want != err.got
}

func AssertArgsAmount(logger *slog.Logger, c cmd.Command, args []string) {
	err := ArgsAmountError{
		want: c.ArgsAmount(),
		got:  len(args),
	}

	if err.Invalid() {
		if logger == nil {
			logger = slog.Default()
		}
		logger.Warn("invalid args amount", "err", err)
		FailArgsAmount()
	}
}

func AssertMinimumOSArgsAmount(logger *slog.Logger, c cmd.Command) {
	if len(os.Args)-2 < c.ArgsAmount() {
		if logger == nil {
			logger = slog.Default()
		}
		logger.Warn("not enough args")
		FailArgsAmount()
	}
}
