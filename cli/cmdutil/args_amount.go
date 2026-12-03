package cmdutil

import (
	"fmt"
	"os"
)

type ArgsAmountError struct {
	want int
	got  int
}

func (err *ArgsAmountError) Error() string {
	if err.want < 0 {
		return "required amount cannot bne negative"
	}
	if err.want != err.got {
		return fmt.Sprintf("invalid amount; want: %d; got: %d;", err.want, err.got)
	}
	return "no errors"
}

func (err *ArgsAmountError) Invalid() bool {
	return err.want < 0 || err.want != err.got
}

func AssertArgsAmount(amount int) error {
	err := ArgsAmountError{
		want: amount,
		got:  len(os.Args) - 2,
	}

	if err.Invalid() {
		return &err
	}

	return nil
}
