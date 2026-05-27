package main

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// Field describes one generated column in a fixture record.
type Field struct {
	Name    string
	Type    string
	Min     int
	Max     int
	Choices []string
}

var simpleTypes = map[string]bool{
	"string":    true,
	"int":       true,
	"float":     true,
	"bool":      true,
	"uuid":      true,
	"ip":        true,
	"timestamp": true,
}

// ParseSchema reads a line-based schema. Blank lines and lines starting
// with '#' are ignored; every other line must have the form name:type.
func ParseSchema(r io.Reader) ([]Field, error) {
	scanner := bufio.NewScanner(r)
	fields := make([]Field, 0, 16)
	line := 0
	for scanner.Scan() {
		line++
		text := strings.TrimSpace(scanner.Text())
		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}
		field, err := parseField(text)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		fields = append(fields, field)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if len(fields) == 0 {
		return nil, fmt.Errorf("schema defines no fields")
	}
	return fields, nil
}

func parseField(text string) (Field, error) {
	parts := strings.SplitN(text, ":", 2)
	if len(parts) != 2 {
		return Field{}, fmt.Errorf("expected name:type, got %q", text)
	}
	name := strings.TrimSpace(parts[0])
	if name == "" {
		return Field{}, fmt.Errorf("field name is empty")
	}
	spec := strings.TrimSpace(parts[1])
	field := Field{Name: name, Type: spec}
	switch {
	case simpleTypes[spec]:
		return field, nil
	case strings.HasPrefix(spec, "int(") && strings.HasSuffix(spec, ")"):
		lo, hi, err := parseRange(spec[4 : len(spec)-1])
		if err != nil {
			return Field{}, err
		}
		field.Type = "int"
		field.Min, field.Max = lo, hi
		return field, nil
	case strings.HasPrefix(spec, "enum(") && strings.HasSuffix(spec, ")"):
		raw := spec[5 : len(spec)-1]
		choices := strings.Split(raw, "|")
		for i := range choices {
			choices[i] = strings.TrimSpace(choices[i])
			if choices[i] == "" {
				return Field{}, fmt.Errorf("enum choice %d is empty", i)
			}
		}
		if len(choices) < 2 {
			return Field{}, fmt.Errorf("enum needs at least two choices")
		}
		field.Type = "enum"
		field.Choices = choices
		return field, nil
	default:
		return Field{}, fmt.Errorf("unknown type %q", spec)
	}
}

func parseRange(raw string) (int, int, error) {
	parts := strings.SplitN(raw, "..", 2)
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("range %q needs min..max", raw)
	}
	lo, err := strconv.Atoi(strings.TrimSpace(parts[0]))
	if err != nil {
		return 0, 0, fmt.Errorf("bad range minimum %q", parts[0])
	}
	hi, err := strconv.Atoi(strings.TrimSpace(parts[1]))
	if err != nil {
		return 0, 0, fmt.Errorf("bad range maximum %q", parts[1])
	}
	if lo > hi {
		return 0, 0, fmt.Errorf("range minimum %d exceeds maximum %d", lo, hi)
	}
	return lo, hi, nil
}
