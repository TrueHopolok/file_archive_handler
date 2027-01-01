package core_test

import (
	"errors"
	"io"
	"testing"
	"testing/iotest"

	"github.com/TrueHopolok/fah/core"
)

type FakeReadSeeker struct {
	r io.Reader
	s int

	unread bool
	start  bool
}

func NewFakeReadSeeker(r io.Reader, s int) *FakeReadSeeker {
	return &FakeReadSeeker{
		r: r,
		s: s,

		unread: true,
		start:  true,
	}
}

func (f *FakeReadSeeker) Read(p []byte) (int, error) {
	fake := errors.New("it is a fake seeker")
	// cannot be:
	//  unread but not on start
	//  read but on start
	if f.unread != f.start {
		return 0, fake
	}
	f.unread = false
	f.start = false
	return f.r.Read(p)
}

func (f *FakeReadSeeker) Seek(offset int64, whence int) (int64, error) {
	fake := errors.New("it is a fake seeker")
	switch whence {
	case io.SeekStart:
		if f.unread {
			f.start = true
			return 0, nil
		} else {
			return 0, fake
		}
	case io.SeekCurrent:
		return 0, fake
	case io.SeekEnd:
		if f.unread {
			f.start = false
			return int64(f.s), nil
		} else {
			return 0, fake
		}
	default:
		return 0, fake
	}
}

func TestIOErrors(t *testing.T) {
	arch := core.CreateOpenArchive(t)
	defer func() {
		core.CheckCloseError(t, arch.Close())
	}()

	boom := errors.New("boom")
	stream := NewFakeReadSeeker(iotest.ErrReader(boom), 100)
	_, err := arch.Add(core.AddEntryOptions{
		FileStream:  stream,
		EntryName:   core.GetFilePath(t),
		FileName:    core.GetFilePath(t),
		CompactFlag: core.CFlagAutomaticCompact,
	})
	if err == nil || !errors.Is(err, boom) {
		t.Fatal(err)
	}
}
