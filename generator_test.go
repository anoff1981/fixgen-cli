package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

const sampleSchema = `# nginx access log fixture
remote_addr:ip
request_method:enum(GET|POST|PUT|DELETE)
status:int(200..599)
body_bytes:int(0..65535)
request_time:float
upstream_ok:bool
request_id:uuid
timestamp:timestamp
`

func TestParseSchema(t *testing.T) {
	fields, err := ParseSchema(strings.NewReader(sampleSchema))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(fields) != 8 {
		t.Fatalf("got %d fields, want 8", len(fields))
	}
	if fields[1].Type != "enum" || len(fields[1].Choices) != 4 {
		t.Fatalf("unexpected enum field: %+v", fields[1])
	}
	if fields[2].Min != 200 || fields[2].Max != 599 {
		t.Fatalf("unexpected int bounds: %+v", fields[2])
	}
}

func TestParseSchemaErrors(t *testing.T) {
	cases := []string{
		"status",
		"status:decimal",
		"status:int(600..200)",
		"status:int(1)",
		"method:enum(GET)",
		"",
		"# only comments\n",
	}
	for _, tc := range cases {
		if _, err := ParseSchema(strings.NewReader(tc)); err == nil {
			t.Errorf("schema %q should have failed", tc)
		}
	}
}

func TestGenerateDeterministic(t *testing.T) {
	fields, err := ParseSchema(strings.NewReader(sampleSchema))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	first, err := json.Marshal(NewGenerator(9).Generate(fields, 5))
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	second, err := json.Marshal(NewGenerator(9).Generate(fields, 5))
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	third, err := json.Marshal(NewGenerator(10).Generate(fields, 5))
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if !bytes.Equal(first, second) {
		t.Fatal("same seed produced different output")
	}
	if bytes.Equal(first, third) {
		t.Fatal("different seeds produced identical output")
	}
}

func TestGenerateRanges(t *testing.T) {
	fields, err := ParseSchema(strings.NewReader(sampleSchema))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	records := NewGenerator(3).Generate(fields, 50)
	if len(records) != 50 {
		t.Fatalf("got %d records, want 50", len(records))
	}
	for _, record := range records {
		status, ok := record["status"].(int)
		if !ok {
			t.Fatalf("status is not an int: %T", record["status"])
		}
		if status < 200 || status > 599 {
			t.Fatalf("status %d outside 200..599", status)
		}
		method, ok := record["request_method"].(string)
		if !ok {
			t.Fatalf("request_method is not a string: %T", record["request_method"])
		}
		if method == "" {
			t.Fatal("request_method is empty")
		}
	}
}
