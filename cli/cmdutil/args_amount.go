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

type ArgsRangeError struct {
	a, b int
	got  int
}

func (err *ArgsRangeError) Error() string {
	err.a, err.b = min(err.a, err.b), max(err.a, err.b)
	if err.a < 0 {
		return "required amount cannot be negative"
	}
	if err.Invalid() {
		return fmt.Sprintf("invalid amount; want: [%d; %d]; got: %d;", err.a, err.b, err.got)
	}
	return "no errors"
}

func (err *ArgsRangeError) Invalid() bool {
	err.a, err.b = min(err.a, err.b), max(err.a, err.b)
	return err.a < 0 || err.a > err.got || err.b < err.got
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

func AssertArgsRange(a, b int) error {
	err := ArgsRangeError{
		a:   a,
		b:   b,
		got: len(os.Args) - 2,
	}

	if err.Invalid() {
		return &err
	}

	return nil
}
