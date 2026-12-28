package core

import (
	"io"
	"math/rand/v2"
	"os"

	"github.com/TrueHopolok/fah/core/index"
	"github.com/TrueHopolok/fah/core/pack"
)

const (
	// Standard behavior.
	// If dead space occupies 50% of the archive space
	// compact will be performed at the end of the operation.
	CFlagAutomaticCompact int = iota

	// Forces compact operation to happen
	// ignoring the dead space percentage.
	CFlagForceCompact

	// Forces skip of the compact operation
	// ignoring the dead space percentage.
	CFlagForceFast
)

const (
	alphabet       = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	alphabetLength = len(alphabet)
	suffixSize     = 10
)

func generateRandStr(n int) string {
	if n <= 0 {
		return ""
	}
	s := make([]byte, n)
	for i := range n {
		s[i] = alphabet[rand.Int()%alphabetLength]
	}
	return string(s)
}

func generateTmpFileName(originalName string) string {
	return originalName + ".tmp." + generateRandStr(suffixSize)
}

func (a *Archive) Compact() error {
	originalName := a.file.Name()
	tmpName := generateTmpFileName(originalName)
	tmp, err := os.OpenFile(tmpName, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0664)
	if err != nil {
		return err
	}
	_, err = tmp.Write(emptyHeader)
	if err != nil {
		return err
	}

	// Write all entries to tmp archive
	// and update index
	entries := a.index.List()
	updatedIndex := index.GetCurrentIndex()
	for _, entry := range entries {
		updPos, err := tmp.Seek(0, io.SeekEnd)
		if err != nil {
			return err
		}
		pos, size, _ := a.index.Extract(entry)
		if err = pack.Move(a.file, tmp, pos, size); err != nil {
			return err
		}
		if err = updatedIndex.Add(entry, updPos, size); err != nil {
			return err
		}
	}
	a.index = updatedIndex

	if err = a.file.Close(); err != nil {
		return err
	}
	a.file = tmp
	buf, err := a.index.MarshalBinary()
	if err != nil {
		return err
	}
	a.footerSize = int64(len(buf))
	a.footerOffset, err = tmp.Seek(0, io.SeekEnd)
	if err != nil {
		return err
	}
	if err = a.writeFooter(); err != nil {
		return err
	}
	if err = a.writeHeader(); err != nil {
		return err
	}
	if err = a.file.Close(); err != nil {
		return err
	}
	if err = os.Rename(tmpName, originalName); err != nil {
		return err
	}
	if a.file, err = os.OpenFile(originalName, os.O_RDWR, 0); err != nil {
		return err
	}
	return nil
}
