package cliout_test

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

func sample() report {
	return report{
		File:   "config.yaml",
		Status: "2 errors & 0 warnings",
		Problems: []problem{
			{Key: "sync.deletes", Line: 12, Text: "must be true or false"},
			{Key: "lang", Line: 3, Text: "unknown language"},
		},
	}
}

func ExampleWrite() {
	if err := cliout.Write(os.Stdout, cliout.FormatTable, sample()); err != nil {
		fmt.Println(err)
	}
	// Output:
	// Config check
	// File: config.yaml
	// Status: 2 errors & 0 warnings
	//
	// Problems
	// Key           Line  Problem
	// sync.deletes  12    must be true or false
	// lang          3     unknown language
}
