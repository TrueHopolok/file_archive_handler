package cmdutil

import "os"

func OpenArchive() (*os.File, error) {
	if len(os.Args) <= 2 {
		return nil, &ArgsAmountError{
			want: 1,
			got:  0,
		}
	}

	archivePath := os.Args[2]
	return os.Open(archivePath)
}
