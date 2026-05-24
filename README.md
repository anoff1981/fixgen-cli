# fixgen-cli

Deterministic fixture generator for structured test data. Reads a line-based
schema and prints JSON records seeded from a fixed integer.

```
go run . schema.txt --count 20 --seed 9
```
