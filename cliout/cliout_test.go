package cliout_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"

	"go.yaml.in/yaml/v3"

	"github.com/Windemiatrix/go-libs/cliout"
)

type countWriter struct {
	calls int
	buf   bytes.Buffer
	err   error
}

func (w *countWriter) Write(p []byte) (int, error) {
	w.calls++
	if w.err != nil {
		return 0, w.err
	}
	return w.buf.Write(p)
}

type doc cliout.Document

func (d doc) Document() cliout.Document { return cliout.Document(d) }

type tagged struct {
	Name string `json:"name" yaml:"name"`
}

func (tagged) Document() cliout.Document { return cliout.Document{Title: "doc"} }

type badJSON struct{}

func (badJSON) MarshalJSON() ([]byte, error) { return nil, errors.New("bad json") }

type badYAML struct{}

func (badYAML) MarshalYAML() (any, error) { return nil, errors.New("bad yaml") }

func output(t *testing.T, f cliout.Format, d cliout.Document) string {
	t.Helper()
	var b bytes.Buffer
	if err := cliout.Write(&b, f, doc(d)); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

// str builds a string from code points: the file stays ASCII, so a reviewer
// sees every invisible character.
func str(rs ...rune) string { return string(rs) }

const bs = "\\"

func TestParseFormat(t *testing.T) {
	t.Parallel()
	tests := []struct {
		in      string
		want    cliout.Format
		wantErr bool
	}{
		{in: "text", want: cliout.FormatText},
		{in: "table", want: cliout.FormatTable},
		{in: "json", want: cliout.FormatJSON},
		{in: "yaml", want: cliout.FormatYAML},
		{in: "", wantErr: true},
		{in: "JSON", wantErr: true},
		{in: " json", wantErr: true},
		{in: "json\n", wantErr: true},
		{in: "xml", wantErr: true},
	}
	for _, tc := range tests {
		t.Run(fmt.Sprintf("%+q", tc.in), func(t *testing.T) {
			t.Parallel()
			got, err := cliout.ParseFormat(tc.in)
			if got != tc.want {
				t.Errorf("format = %q, want %q", got, tc.want)
			}
			if !tc.wantErr {
				if err != nil {
					t.Errorf("err = %v, want nil", err)
				}
				return
			}
			if !errors.Is(err, cliout.ErrUnknownFormat) {
				t.Fatalf("err = %v, want ErrUnknownFormat", err)
			}
			if q := fmt.Sprintf("%q", tc.in); !strings.Contains(err.Error(), q) {
				t.Errorf("err = %q, want it to hold %s", err, q)
			}
		})
	}
}

func TestWriteErrors(t *testing.T) {
	t.Parallel()
	const marker = "not-a-secret-c10u"
	columns := []string{"a", "b"}
	tests := []struct {
		name   string
		f      cliout.Format
		v      any
		target error
	}{
		{"empty format", "", sample(), cliout.ErrUnknownFormat},
		{"unknown format", "xml", sample(), cliout.ErrUnknownFormat},
		{"text not a tabler", cliout.FormatText, struct{}{}, cliout.ErrNotTabler},
		{"table not a tabler", cliout.FormatTable, struct{}{}, cliout.ErrNotTabler},
		{"text nil", cliout.FormatText, nil, cliout.ErrNotTabler},
		{"table nil", cliout.FormatTable, nil, cliout.ErrNotTabler},
		{"text short row", cliout.FormatText, doc{Tables: []cliout.Table{{Columns: columns, Rows: [][]string{{"x"}}}}}, nil},
		{"table short row", cliout.FormatTable, doc{Tables: []cliout.Table{{Columns: columns, Rows: [][]string{{"x"}}}}}, nil},
		{"text long row", cliout.FormatText, doc{Tables: []cliout.Table{{Columns: columns, Rows: [][]string{{"x", "y", "z"}}}}}, nil},
		{"table long row", cliout.FormatTable, doc{Tables: []cliout.Table{{Columns: columns, Rows: [][]string{{"x", "y", "z"}}}}}, nil},
		{"text marker", cliout.FormatText, doc{Tables: []cliout.Table{{Columns: []string{marker, "b"}, Rows: [][]string{{marker}}}}}, nil},
		{"table marker", cliout.FormatTable, doc{Tables: []cliout.Table{{Columns: []string{marker, "b"}, Rows: [][]string{{marker}}}}}, nil},
		{"json channel", cliout.FormatJSON, make(chan int), nil},
		{"json MarshalJSON error", cliout.FormatJSON, badJSON{}, nil},
		{"yaml MarshalYAML error", cliout.FormatYAML, badYAML{}, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var w countWriter
			err := cliout.Write(&w, tc.f, tc.v)
			if err == nil {
				t.Fatal("err = nil")
			}
			if tc.target != nil && !errors.Is(err, tc.target) {
				t.Errorf("err = %v, want %v", err, tc.target)
			}
			if strings.Contains(err.Error(), marker) {
				t.Errorf("err = %q holds a value of the document", err)
			}
			if w.calls != 0 {
				t.Errorf("w.Write calls = %d, want 0", w.calls)
			}
		})
	}
}

func TestWriteOnce(t *testing.T) {
	t.Parallel()
	errBoom := errors.New("boom")
	for _, f := range []cliout.Format{cliout.FormatText, cliout.FormatTable, cliout.FormatJSON, cliout.FormatYAML} {
		t.Run(string(f), func(t *testing.T) {
			t.Parallel()
			var w countWriter
			if err := cliout.Write(&w, f, sample()); err != nil {
				t.Fatal(err)
			}
			if w.calls != 1 {
				t.Errorf("w.Write calls = %d, want 1", w.calls)
			}
			if w.buf.Len() == 0 {
				t.Error("nothing written")
			}

			failing := countWriter{err: errBoom}
			if err := cliout.Write(&failing, f, sample()); !errors.Is(err, errBoom) {
				t.Errorf("err = %v, want the error of w.Write", err)
			}
			if failing.calls != 1 {
				t.Errorf("failing w.Write calls = %d, want 1", failing.calls)
			}
		})
	}
}

func TestWriteTags(t *testing.T) {
	t.Parallel()
	tests := []struct {
		f    cliout.Format
		want string
	}{
		{cliout.FormatJSON, "{\n  \"name\": \"x\"\n}\n"},
		{cliout.FormatYAML, "name: x\n"},
	}
	for _, tc := range tests {
		t.Run(string(tc.f), func(t *testing.T) {
			t.Parallel()
			var b bytes.Buffer
			if err := cliout.Write(&b, tc.f, tagged{Name: "x"}); err != nil {
				t.Fatal(err)
			}
			if got := b.String(); got != tc.want {
				t.Errorf("output = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestWriteEmpty(t *testing.T) {
	t.Parallel()
	onlyTable := cliout.Document{Tables: []cliout.Table{{
		Title:   "Problems",
		Columns: []string{"Key", "Line"},
		Rows:    [][]string{{"a", "1"}},
	}}}
	noRows := cliout.Document{Tables: []cliout.Table{{
		Title:   "Problems",
		Columns: []string{"Key", "Line"},
	}}}
	tests := []struct {
		name string
		f    cliout.Format
		d    cliout.Document
		want string
	}{
		{"text empty document", cliout.FormatText, cliout.Document{}, ""},
		{"table empty document", cliout.FormatTable, cliout.Document{}, ""},
		{"text only a table", cliout.FormatText, onlyTable, "Problems\nKey: a\nLine: 1\n"},
		{"table only a table", cliout.FormatTable, onlyTable, "Problems\nKey  Line\na    1\n"},
		{"text table without rows", cliout.FormatText, noRows, "Problems\n"},
		{"table table without rows", cliout.FormatTable, noRows, "Problems\nKey  Line\n"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var w countWriter
			if err := cliout.Write(&w, tc.f, doc(tc.d)); err != nil {
				t.Fatal(err)
			}
			if w.calls != 1 {
				t.Errorf("w.Write calls = %d, want 1", w.calls)
			}
			if got := w.buf.String(); got != tc.want {
				t.Errorf("output = %q, want %q", got, tc.want)
			}
		})
	}
}

type place struct {
	name string
	set  func(d *cliout.Document, s string)
}

var places = []place{
	{"title", func(d *cliout.Document, s string) { d.Title = s }},
	{"key", func(d *cliout.Document, s string) { d.Fields[0].Key = s }},
	{"value", func(d *cliout.Document, s string) { d.Fields[0].Value = s }},
	{"table title", func(d *cliout.Document, s string) { d.Tables[0].Title = s }},
	{"column", func(d *cliout.Document, s string) { d.Tables[0].Columns[0] = s }},
	{"cell", func(d *cliout.Document, s string) { d.Tables[0].Rows[0][0] = s }},
}

func baseDocument(p place, s string) cliout.Document {
	d := cliout.Document{
		Title:  "T",
		Fields: []cliout.Field{{Key: "K", Value: "V"}},
		Tables: []cliout.Table{{
			Title:   "TT",
			Columns: []string{"C1", "C2"},
			Rows:    [][]string{{"R1", "R2"}},
		}},
	}
	p.set(&d, s)
	return d
}

func TestEscape(t *testing.T) {
	t.Parallel()
	type row struct{ in, want string }
	rows := []row{
		{"\x1b[31m", bs + "u001b[31m"},
		{"\x00", bs + "u0000"},
		{"\t", bs + "u0009"},
		{"\n", bs + "u000a"},
		{"\x7f", bs + "u007f"},
		{"\r", bs + "u000d"},
		{"\b", bs + "u0008"},
		{str(0x85), bs + "u0085"},
		{str(0x9b), bs + "u009b"},
	}
	for _, c := range []struct {
		r    rune
		want string
	}{
		{0x061c, bs + "u061c"}, {0x200e, bs + "u200e"}, {0x200f, bs + "u200f"},
		{0x202a, bs + "u202a"}, {0x202b, bs + "u202b"}, {0x202c, bs + "u202c"},
		{0x202d, bs + "u202d"}, {0x202e, bs + "u202e"},
		{0x2066, bs + "u2066"}, {0x2067, bs + "u2067"}, {0x2068, bs + "u2068"},
		{0x2069, bs + "u2069"},
		{0x2028, bs + "u2028"}, {0x2029, bs + "u2029"},
	} {
		rows = append(rows, row{string(c.r), c.want})
	}
	unchanged := []string{
		str(0x41e, 0x442, 0x43f, 0x443, 0x441, 0x43a) + " 2024",
		str(0x451),
		" ",
		"IMG_0001.HEIC",
		str(0x2065),
		str(0x2070),
		str(0xa0),
		str(0x202f),
		str(0x200b),
		str(0x2060),
		str(0x2027),
		str(0x2010),
		str(0x61b),
		str(0x206a),
		str(0x1F468, 0x200d, 0x1F469, 0x200d, 0x1F467),
		str(0x2764, 0xfe0f),
		str(0x1F3F4, 0xE0067, 0xE0062, 0xE0065, 0xE006E, 0xE0067, 0xE007F),
		str(0x438, 0x306),
		str(0x65e5, 0x672c),
		str(0x645, 0x631, 0x62d, 0x628, 0x627),
	}
	for _, s := range unchanged {
		rows = append(rows, row{s, s})
	}
	rows = append(rows,
		row{"\xff", str(0xfffd)},
		row{"\x9b[31m", str(0xfffd) + "[31m"},
	)

	for _, p := range places {
		for _, f := range []cliout.Format{cliout.FormatText, cliout.FormatTable} {
			for i, tc := range rows {
				t.Run(fmt.Sprintf("%s/%s/%d_%+q", p.name, f, i, tc.in), func(t *testing.T) {
					t.Parallel()
					got := output(t, f, baseDocument(p, tc.in))
					if !strings.Contains(got, tc.want) {
						t.Errorf("output %q lacks %q", got, tc.want)
					}
					if ref := output(t, f, baseDocument(p, tc.want)); got != ref {
						t.Errorf("output = %q, want the layout of %q", got, ref)
					}
					if !utf8.ValidString(tc.in) {
						return
					}
					for _, r := range tc.in {
						if r != '\n' && tc.in != tc.want && !strings.ContainsRune(tc.want, r) && strings.ContainsRune(got, r) {
							t.Errorf("output %q holds %U", got, r)
						}
					}
				})
			}
		}
	}
}

func TestMachineFormatsKeepValues(t *testing.T) {
	t.Parallel()
	values := []string{
		"\x1b[31m", "\x00", "\x7f", str(0x85), str(0x9b), str(0x202e), str(0x200f),
		str(0x61c), str(0x2028), str(0x2029), "\t", "a\r\nb",
	}
	for i, s := range values {
		t.Run(fmt.Sprintf("json/%d_%+q", i, s), func(t *testing.T) {
			t.Parallel()
			var b bytes.Buffer
			if err := cliout.Write(&b, cliout.FormatJSON, report{Status: s}); err != nil {
				t.Fatal(err)
			}
			var got report
			if err := json.Unmarshal(b.Bytes(), &got); err != nil {
				t.Fatalf("output %q: %v", b.String(), err)
			}
			if got.Status != s {
				t.Errorf("status = %q, want %q", got.Status, s)
			}
			if bytes.ContainsRune(b.Bytes(), 0x1b) {
				t.Errorf("output %q holds ESC", b.String())
			}
		})
		t.Run(fmt.Sprintf("yaml/%d_%+q", i, s), func(t *testing.T) {
			t.Parallel()
			var b bytes.Buffer
			if err := cliout.Write(&b, cliout.FormatYAML, report{Status: s}); err != nil {
				t.Fatal(err)
			}
			var got report
			if err := yaml.Unmarshal(b.Bytes(), &got); err != nil {
				t.Fatalf("output %q: %v", b.String(), err)
			}
			if got.Status != s {
				t.Errorf("status = %q, want %q", got.Status, s)
			}
			if bytes.ContainsRune(b.Bytes(), 0x1b) {
				t.Errorf("output %q holds ESC", b.String())
			}
		})
	}
}
