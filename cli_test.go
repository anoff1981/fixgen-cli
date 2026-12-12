package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestRunRejectsBadCount(t *testing.T) {
	var out, errBuf bytes.Buffer
	if err := run([]string{"schema.txt", "--count", "-1"}, &out, &errBuf); err == nil {
		t.Fatal("expected an error for a negative count")
	}
}

func TestRunWritesRecords(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "schema.txt")
	if err := os.WriteFile(path, []byte("status:int(200..204)\n"), 0o644); err != nil {
		t.Fatalf("write schema: %v", err)
	}
	var out, errBuf bytes.Buffer
	if err := run([]string{path, "--count", "3", "--seed", "7"}, &out, &errBuf); err != nil {
		t.Fatalf("run: %v", err)
	}
	var records []map[string]any
	if err := json.Unmarshal(out.Bytes(), &records); err != nil {
		t.Fatalf("decode output: %v", err)
	}
	if len(records) != 3 {
		t.Fatalf("got %d records, want 3", len(records))
	}
}
