package cliout

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"text/tabwriter"
	"unicode"

	"go.yaml.in/yaml/v3"
)

func render(buf *bytes.Buffer, f Format, v any) error {
	switch f {
	case FormatJSON:
		e := json.NewEncoder(buf)
		e.SetEscapeHTML(false)
		e.SetIndent("", "  ")
		return e.Encode(v)
	case FormatYAML:
		e := yaml.NewEncoder(buf)
		e.SetIndent(2)
		if err := e.Encode(v); err != nil {
			return err
		}
		return e.Close()
	case FormatText, FormatTable:
		t, ok := v.(Tabler)
		if !ok {
			return ErrNotTabler
		}
		return writeDocument(buf, t.Document(), f == FormatTable)
	}
	return fmt.Errorf("%w %q", ErrUnknownFormat, string(f))
}

func writeDocument(buf *bytes.Buffer, d Document, aligned bool) error {
	for _, t := range d.Tables {
		for i, row := range t.Rows {
			if len(row) != len(t.Columns) {
				return fmt.Errorf("cliout: row %d of table %q has %d cells for %d columns", i, t.Title, len(row), len(t.Columns))
			}
		}
	}
	if d.Title != "" {
		buf.WriteString(escape(d.Title) + "\n")
	}
	for _, f := range d.Fields {
		buf.WriteString(escape(f.Key) + ": " + escape(f.Value) + "\n")
	}
	for _, t := range d.Tables {
		if buf.Len() > 0 {
			buf.WriteString("\n")
		}
		if t.Title != "" {
			buf.WriteString(escape(t.Title) + "\n")
		}
		if aligned {
			if err := writeAligned(buf, t); err != nil {
				return err
			}
			continue
		}
		for i, row := range t.Rows {
			if i > 0 {
				buf.WriteString("\n")
			}
			for j, c := range row {
				buf.WriteString(escape(t.Columns[j]) + ": " + escape(c) + "\n")
			}
		}
	}
	return nil
}

func writeAligned(buf *bytes.Buffer, t Table) error {
	tw := tabwriter.NewWriter(buf, 0, 0, 2, ' ', 0)
	for _, row := range append([][]string{t.Columns}, t.Rows...) {
		cells := make([]string, len(row))
		for i, c := range row {
			cells[i] = escape(c)
		}
		if _, err := fmt.Fprintln(tw, strings.Join(cells, "\t")); err != nil {
			return err
		}
	}
	return tw.Flush()
}

func escape(s string) string {
	var b strings.Builder
	for _, r := range s {
		if unicode.IsControl(r) || unicode.In(r, unicode.Bidi_Control, unicode.Zl, unicode.Zp) {
			fmt.Fprintf(&b, `\u%04x`, r)
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}
