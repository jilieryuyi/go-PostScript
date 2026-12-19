## Increment 1083 — Parser maximum coordinate delta boundary

- [x] Inspect the existing source-coordinate validation rules and grouped Parser coverage.
- [ ] Add a regression case for the largest representable non-negative `int` offset and line coordinate.
- [ ] Keep the case in `parser/parser_test.go`; do not add a test file.
- [ ] Run focused Parser tests and full `go test ./...` when a runner is available; record results without assuming success.
- [ ] Inspect Actions and repair any concrete CI failure.
