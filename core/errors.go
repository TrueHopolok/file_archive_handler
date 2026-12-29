package core

import "errors"

var (
	ErrorCorruptedHeader = errors.New("corrupted header")

	ErrorAlreadyExist = errors.New("entry already exists")
	ErrorNotFound     = errors.New("entry not found")
	ErrorTODO         = errors.New("TODO")
)
