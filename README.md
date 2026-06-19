# fixgen-cli

Deterministic fixture generator for structured test data. It reads a line-based
schema and prints JSON records, seeded from a fixed integer so repeated runs
produce identical output.

```
go run . schema.txt --count 20 --seed 9
```

Each schema line is `name:type`. Supported types are `string`, `int`,
`int(min..max)`, `float`, `bool`, `enum(a|b|c)`, `uuid`, `ip`, and
`timestamp`. Blank lines and `#` comments are skipped.

Run the tests with `go test ./...`.
