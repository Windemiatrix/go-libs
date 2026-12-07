# cliout

**English** | [Русский](README.md)

[![Go Reference](https://pkg.go.dev/badge/github.com/Windemiatrix/go-libs/cliout.svg)](https://pkg.go.dev/github.com/Windemiatrix/go-libs/cliout)

A Go library that writes the result of a command as text, a table, JSON or YAML. It suits a program with an `--output` flag: the user picks the format, and you describe the result once.

## Installation

Run `go get github.com/Windemiatrix/go-libs/cliout@latest`. Requires Go 1.26 or later.

## Writing a result

Describe the result with a struct that has `json` and `yaml` tags. Add a `Document() cliout.Document` method: it lays the result out for people. A type with this method implements the `cliout.Tabler` interface, `interface { Document() cliout.Document }`. `Write` writes the result in the format you need.

```go
package main

import (
	"fmt"
	"os"
	"strconv"

	"github.com/Windemiatrix/go-libs/cliout"
)

type problem struct {
	Key  string `json:"key" yaml:"key"`
	Line int    `json:"line" yaml:"line"`
	Text string `json:"text" yaml:"text"`
}

type report struct {
	File     string    `json:"file" yaml:"file"`
	Status   string    `json:"status" yaml:"status"`
	Problems []problem `json:"problems" yaml:"problems"`
}

func (r report) Document() cliout.Document {
	rows := make([][]string, 0, len(r.Problems))
	for _, p := range r.Problems {
		rows = append(rows, []string{p.Key, strconv.Itoa(p.Line), p.Text})
	}
	return cliout.Document{
		Title: "Config check",
		Fields: []cliout.Field{
			{Key: "File", Value: r.File},
			{Key: "Status", Value: r.Status},
		},
		Tables: []cliout.Table{{
			Title:   "Problems",
			Columns: []string{"Key", "Line", "Problem"},
			Rows:    rows,
		}},
	}
}

func main() {
	r := report{
		File:   "config.yaml",
		Status: "2 errors & 0 warnings",
		Problems: []problem{
			{Key: "sync.deletes", Line: 12, Text: "must be true or false"},
			{Key: "lang", Line: 3, Text: "unknown language"},
		},
	}
	if err := cliout.Write(os.Stdout, cliout.FormatTable, r); err != nil {
		fmt.Println(err)
	}
}
```

Output:

```
Config check
File: config.yaml
Status: 2 errors & 0 warnings

Problems
Key           Line  Problem
sync.deletes  12    must be true or false
lang          3     unknown language
```

The same `r` in other formats. `cliout.FormatJSON` writes it by its `json` tags and does not escape `&`, `<` and `>`. The full `json` output is in [example_formats_test.go](example_formats_test.go). Every line of output, the last one included, ends with a line feed. The output of `cliout.FormatText` and `cliout.FormatYAML`, in that order:

```text
Config check
File: config.yaml
Status: 2 errors & 0 warnings

Problems
Key: sync.deletes
Line: 12
Problem: must be true or false

Key: lang
Line: 3
Problem: unknown language
```

```yaml
file: config.yaml
status: 2 errors & 0 warnings
problems:
  - key: sync.deletes
    line: 12
    text: must be true or false
  - key: lang
    line: 3
    text: unknown language
```

Parse the format name from the flag like this. The name must match exactly, in lower case. An unknown name gives an error that `errors.Is(err, cliout.ErrUnknownFormat)` recognizes. The API has no list of names: write the list for the flag help yourself. The code below is a fragment: add the `errors` and `fmt` imports.

```go
f, err := cliout.ParseFormat("table")
fmt.Println(f, err)

_, err = cliout.ParseFormat("xml")
fmt.Println(errors.Is(err, cliout.ErrUnknownFormat))
fmt.Println(err)
```

Output:

```
table <nil>
true
cliout: unknown format "xml"
```

## Formats

| Format | Constant | What it writes | Needs `Document()` |
|---|---|---|---|
| `text` | `cliout.FormatText` | A title, lines `Key: Value`, table rows cell by cell | yes |
| `table` | `cliout.FormatTable` | The same, but tables are aligned by column | yes |
| `json` | `cliout.FormatJSON` | The value by its `json` tags, indented by 2 spaces | no |
| `yaml` | `cliout.FormatYAML` | The value by its `yaml` tags, indented by 2 spaces | no |

For `text` and `table` the value must implement `Tabler`, or `Write` returns `ErrNotTabler`. `Document`, `Field` and `Table` have no required fields; an empty `Title` is not written. `Value` and table cells are strings, so convert numbers yourself. Each row in `Rows` has as many cells as `Columns`, or `Write` returns an error. `Write` accepts a value or a pointer; if `Document()` is declared on `*T`, pass a pointer. The zero `Format` is not a format.

`Write` calls `w.Write` once. On an error it writes nothing, so half a document never reaches stdout.

## Escaping

In `text` and `table`, the library replaces dangerous characters with `\uXXXX` in lower-case digits. This applies to every string of a `Document`: titles, keys, values, columns and cells. Then an untrusted value cannot move the cursor, change colors, break a line or reorder it. These are replaced:

- the control characters C0, DEL and C1, including ESC, line feed and tab;
- the bidirectional controls U+061C, U+200E, U+200F, U+202A–U+202E and U+2066–U+2069;
- the line separators U+2028 and U+2029.

Invalid UTF-8 becomes U+FFFD. Other characters, including emoji and Cyrillic, stay as they are. JSON and YAML write values as they are, and a program that shows them to a person escapes them itself.

## What is not included

The library knows nothing of the terminal. Color, progress, translation of texts and the choice of a format stay with your program.

## Versions

Versions are released with tags `cliout/vX.Y.Z`. The API may change before `v1.0.0`. These changes are incompatible:

- removing or renaming an exported name;
- changing a signature;
- a new method in `Tabler` or a new field in `Field`;
- different bytes of `json` and `yaml` for the same tags.

These changes are compatible: a change in the layout of `text` and `table`, and a wider set of escaped characters. They go into the release notes.

## License

[MIT](LICENSE).
