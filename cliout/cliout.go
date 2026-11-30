// Package cliout writes the result of a command line program in one of four
// formats: text and table for people, JSON and YAML for programs.
//
// Text and table show control characters (C0, DEL, C1), the Unicode
// bidirectional controls (U+061C, U+200E, U+200F, U+202A–U+202E,
// U+2066–U+2069) and the separators U+2028 and U+2029 as \uXXXX, so that a
// value from an untrusted source cannot move the cursor, change colors,
// break a line or reorder it in a terminal. JSON and YAML keep values as
// they are.
//
// The package knows nothing of terminals: colors, progress and the choice of
// a format are the job of the program.
package cliout

import (
	"bytes"
	"errors"
	"fmt"
	"io"
)

// Format is an output format, the value of an --output flag.
type Format string

// The formats that ParseFormat accepts. The zero Format is none of them.
const (
	FormatText  Format = "text"
	FormatTable Format = "table"
	FormatJSON  Format = "json"
	FormatYAML  Format = "yaml"
)

var (
	// ErrUnknownFormat is the error of ParseFormat and Write for a value that
	// is not one of the formats.
	ErrUnknownFormat = errors.New("cliout: unknown format")
	// ErrNotTabler is the error of Write in FormatText or FormatTable for a
	// value that is not a Tabler, nil included.
	ErrNotTabler = errors.New("cliout: the value is not a Tabler")
)

// ParseFormat returns the Format named s. The name must match exactly, in
// lower case; any other s, "" included, gives an error that wraps
// ErrUnknownFormat.
func ParseFormat(s string) (Format, error) {
	switch f := Format(s); f {
	case FormatText, FormatTable, FormatJSON, FormatYAML:
		return f, nil
	}
	return "", fmt.Errorf("%w %q", ErrUnknownFormat, s)
}

// Document is a result laid out for people: a title, key-value fields and
// tables, each part optional.
type Document struct {
	Title  string
	Fields []Field
	Tables []Table
}

// Field is one line "Key: Value" of a Document.
type Field struct {
	Key, Value string
}

// Table is a titled table of a Document. Each row has one cell per column.
type Table struct {
	Title   string
	Columns []string
	Rows    [][]string
}

// Tabler is a result that can be written as FormatText or FormatTable.
type Tabler interface {
	Document() Document
}

// Write writes v to w in format f with a single call of w.Write. On an error
// it does not call w.Write and returns the error.
//
// FormatJSON and FormatYAML encode v by its json and yaml struct tags.
// FormatText and FormatTable write v.Document() and need v to be a Tabler
// (ErrNotTabler); a row whose number of cells differs from the number of
// columns is an error. An unknown f gives an error that wraps
// ErrUnknownFormat.
func Write(w io.Writer, f Format, v any) error {
	var buf bytes.Buffer
	if err := render(&buf, f, v); err != nil {
		return err
	}
	_, err := w.Write(buf.Bytes())
	return err
}
