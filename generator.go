package main

import (
	"fmt"
	"math/rand"
	"strconv"
	"time"
)

// Generator produces deterministic values from a seeded PRNG.
type Generator struct {
	rnd *rand.Rand
}

// NewGenerator builds a generator with a fixed seed.
func NewGenerator(seed int64) *Generator {
	return &Generator{rnd: rand.New(rand.NewSource(seed))}
}

var words = []string{
	"alpha", "bravo", "cedar", "delta", "ember", "fjord",
	"garnet", "harbor", "indigo", "jasper", "kestrel", "lumen",
}

// Generate builds count records, each mapping field name to a value.
func (g *Generator) Generate(fields []Field, count int) []map[string]any {
	records := make([]map[string]any, 0, count)
	for i := 0; i < count; i++ {
		record := make(map[string]any, len(fields))
		for _, field := range fields {
			record[field.Name] = g.value(field)
		}
		records = append(records, record)
	}
	return records
}

func (g *Generator) value(f Field) any {
	switch f.Type {
	case "int":
		if f.Max <= f.Min {
			return f.Min
		}
		return f.Min + g.rnd.Intn(f.Max-f.Min+1)
	case "float":
		return float64(g.rnd.Intn(10000)) / 100
	case "bool":
		return g.rnd.Intn(2) == 1
	case "enum":
		return f.Choices[g.rnd.Intn(len(f.Choices))]
	case "uuid":
		return g.uuid()
	case "ip":
		return fmt.Sprintf("10.%d.%d.%d", g.rnd.Intn(256), g.rnd.Intn(256), g.rnd.Intn(256))
	case "timestamp":
		base := time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC)
		offset := time.Duration(g.rnd.Intn(86400*30)) * time.Second
		return base.Add(offset).Format(time.RFC3339)
	default:
		return words[g.rnd.Intn(len(words))] + "-" + strconv.Itoa(g.rnd.Intn(1000))
	}
}

func (g *Generator) uuid() string {
	buf := make([]byte, 16)
	for i := range buf {
		buf[i] = byte(g.rnd.Intn(256))
	}
	buf[6] = (buf[6] & 0x0f) | 0x40
	buf[8] = (buf[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", buf[0:4], buf[4:6], buf[6:8], buf[8:10], buf[10:16])
}
