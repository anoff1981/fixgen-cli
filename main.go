package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "fixgen:", err)
		os.Exit(1)
	}
}

// run parses arguments, loads the schema and writes the generated records.
// Flags may appear before or after the schema path.
func run(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("fixgen", flag.ContinueOnError)
	fs.SetOutput(stderr)
	count := fs.Int("count", 1, "number of records to emit")
	seed := fs.Int64("seed", 0, "seed for the deterministic generator")

	schemaPath := ""
	rest := args
	for len(rest) > 0 {
		if strings.HasPrefix(rest[0], "-") {
			if err := fs.Parse(rest); err != nil {
				return err
			}
			for _, extra := range fs.Args() {
				if schemaPath != "" {
					return fmt.Errorf("unexpected argument %q", extra)
				}
				schemaPath = extra
			}
			rest = nil
			continue
		}
		if schemaPath != "" {
			return fmt.Errorf("unexpected argument %q", rest[0])
		}
		schemaPath = rest[0]
		rest = rest[1:]
	}

	if schemaPath == "" {
		return fmt.Errorf("usage: fixgen <schema> --count N --seed S")
	}
	if *count < 0 || *count > 10000 {
		return fmt.Errorf("count %d outside 0..10000", *count)
	}

	file, err := os.Open(schemaPath)
	if err != nil {
		return err
	}
	defer file.Close()

	fields, err := ParseSchema(file)
	if err != nil {
		return err
	}

	records := NewGenerator(*seed).Generate(fields, *count)
	encoder := json.NewEncoder(stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(records)
}
