// Package journal keeps in a file the lines that changed a shop, to run them again the next time.
//
//strict:io
package journal

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

// Journal is a file of lines, to which more are added.
type Journal struct {
	file *os.File
	size int64 // of the lines that are whole
	cut  bool  // whether after them there may be a part of another
}

func errCannotOpen(path string) error {
	return fmt.Errorf("cannot open %s", path)
}

// Open opens a journal, or makes it, and gives each of its lines to redo, which says false if it is not one that a
// journal may have. A last line without its end was cut while it was being written, and is taken out.
func Open(path string, redo func(line string) bool) (*Journal, error) {
	file, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o644)
	if err != nil {
		return nil, errCannotOpen(path)
	}
	j := &Journal{file: file, size: 0, cut: false}
	if err := j.read(path, redo); err != nil {
		if errClosing := file.Close(); errClosing != nil {
			return nil, errClosing
		}
		return nil, err
	}
	return j, nil
}

// read gives to redo each of the lines that are whole, and takes out what is after them.
func (j *Journal) read(path string, redo func(line string) bool) error {
	info, err := j.file.Stat()
	if err != nil {
		return errCannotOpen(path)
	}
	// No more than its size, since a device may have no end.
	r := bufio.NewReader(io.NewSectionReader(j.file, 0, info.Size()))
	for n := 1; ; n++ {
		text, err := r.ReadString('\n')
		if errors.Is(err, io.EOF) {
			j.cut = text != ""
			break
		}
		if err != nil {
			return errCannotOpen(path)
		}
		if !redo(strings.TrimSuffix(text, "\n")) {
			return fmt.Errorf("%s line %d is wrong", path, n)
		}
		j.size += int64(len(text))
	}
	if err := j.trim(); err != nil {
		return errCannotOpen(path)
	}
	return nil
}

// Keep adds a line. If it gives an error, nothing of the line stays in the file.
func (j *Journal) Keep(line string) error {
	if err := j.trim(); err != nil {
		return err
	}
	n, err := j.file.WriteAt([]byte(line+"\n"), j.size)
	if err != nil {
		j.cut = true // n does not tell: it may be 0 when a part was written
		return errors.Join(err, j.trim())
	}
	j.size += int64(n)
	return nil
}

// trim takes out the part of a line that there may be at the end.
func (j *Journal) trim() error {
	if !j.cut {
		return nil
	}
	if err := j.file.Truncate(j.size); err != nil {
		return err
	}
	j.cut = false
	return nil
}
