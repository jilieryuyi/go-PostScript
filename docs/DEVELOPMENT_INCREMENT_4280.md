# Development increment 4280 — strict JPEG background parsing

- **Priority:** conversion CLI correctness and invalid-option diagnostics.
- **Finding:** `fmt.Sscanf` with a width-limited hexadecimal verb can accept a valid leading nibble while leaving an invalid trailing character unconsumed. That allowed malformed values such as `#1g0000` to be accepted as a background color.
- **Change:** `parseBackground` now uses `strconv.ParseUint` for each complete two-character hexadecimal component. Parsing must consume the entire component and fit in eight bits.
- **Regression coverage:** extended the existing CLI background parser test with invalid trailing characters, punctuation, and embedded whitespace. Existing valid six-digit RGB behavior is unchanged.
- **Validation:** not executed in the GitHub editing environment (no Go runtime is exposed by the connected repository tools). Run `gofmt -w cmd/gops/main.go cmd/gops/main_test.go`, `go test ./cmd/gops -run '^TestParseBackground$' -count=1`, then `go test ./... -json -timeout=300s`.
- **Next:** implement a repeatable PDF serialization benchmark for large and repeated image resources, then use measurements to decide whether further memory changes are justified.
