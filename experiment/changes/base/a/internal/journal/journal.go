// Package journal keeps lines in a file, to go through them again the next time
// that the program starts.
package journal

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"
)

// Journal is a file of lines. It is not safe for concurrent use.
type Journal struct {
	file *os.File
	size int64 // of its whole lines
}

// Open opens the journal of a file, which it makes if there is none, and calls
// replay with each of its lines, without its end. Replay returns false for a
// line that a journal cannot have, and then Open fails and leaves the file as it
// was. A last line with no end was cut while it was being written: Open takes it
// out.
func Open(name string, replay func(line string) bool) (*Journal, error) {
	cannotOpen := fmt.Errorf("cannot open %s", name)
	file, err := os.OpenFile(name, os.O_RDWR|os.O_CREATE, 0o644)
	if err != nil {
		return nil, cannotOpen
	}
	text, err := read(file)
	if err != nil {
		file.Close()
		return nil, cannotOpen
	}

	whole := text[:bytes.LastIndexByte(text, '\n')+1]
	n := 0
	for line := range strings.Lines(string(whole)) {
		n++
		if !replay(strings.TrimSuffix(line, "\n")) {
			file.Close()
			return nil, fmt.Errorf("%s line %d is wrong", name, n)
		}
	}
	if len(whole) < len(text) {
		if err := file.Truncate(int64(len(whole))); err != nil {
			file.Close()
			return nil, cannotOpen
		}
	}
	return &Journal{file: file, size: int64(len(whole))}, nil
}

// read reads as much as the file has now, so that one with no end, as a device,
// does not go on forever.
func read(file *os.File) ([]byte, error) {
	info, err := file.Stat()
	if err != nil {
		return nil, err
	}
	return io.ReadAll(io.NewSectionReader(file, 0, info.Size()))
}

// Append writes a line at the end. When it returns, the line is in the file or,
// with an error, nothing of it is.
func (j *Journal) Append(line string) error {
	n, err := j.file.WriteAt([]byte(line+"\n"), j.size)
	if err != nil {
		// If this fails too, what is left has no end: the next line is written
		// over it, or the next Open takes it out.
		_ = j.file.Truncate(j.size)
		return fmt.Errorf("append to journal: %w", err)
	}
	j.size += int64(n)
	return nil
}
