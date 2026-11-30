package cliout_test

import (
	"errors"
	"fmt"
	"os"

	"github.com/Windemiatrix/go-libs/cliout"
)

func ExampleParseFormat() {
	f, err := cliout.ParseFormat("table")
	fmt.Println(f, err)

	_, err = cliout.ParseFormat("xml")
	fmt.Println(errors.Is(err, cliout.ErrUnknownFormat))
	fmt.Println(err)
	// Output:
	// table <nil>
	// true
	// cliout: unknown format "xml"
}

func ExampleWrite_text() {
	if err := cliout.Write(os.Stdout, cliout.FormatText, sample()); err != nil {
		fmt.Println(err)
	}
	// Output:
	// Config check
	// File: config.yaml
	// Status: 2 errors & 0 warnings
	//
	// Problems
	// Key: sync.deletes
	// Line: 12
	// Problem: must be true or false
	//
	// Key: lang
	// Line: 3
	// Problem: unknown language
}

func ExampleWrite_json() {
	if err := cliout.Write(os.Stdout, cliout.FormatJSON, sample()); err != nil {
		fmt.Println(err)
	}
	// Output:
	// {
	//   "file": "config.yaml",
	//   "status": "2 errors & 0 warnings",
	//   "problems": [
	//     {
	//       "key": "sync.deletes",
	//       "line": 12,
	//       "text": "must be true or false"
	//     },
	//     {
	//       "key": "lang",
	//       "line": 3,
	//       "text": "unknown language"
	//     }
	//   ]
	// }
}

func ExampleWrite_yaml() {
	if err := cliout.Write(os.Stdout, cliout.FormatYAML, sample()); err != nil {
		fmt.Println(err)
	}
	// Output:
	// file: config.yaml
	// status: 2 errors & 0 warnings
	// problems:
	//   - key: sync.deletes
	//     line: 12
	//     text: must be true or false
	//   - key: lang
	//     line: 3
	//     text: unknown language
}
