# Increment 774 — Composite and BOS maximum-depth boundary fuzzing

- [ ] Archive this plan before implementation on main.
- [ ] Add `FuzzParserCompositeDepthBoundaries` to the existing `parser/parser_test.go`; do not create a new test file.
- [ ] Generate heterogeneous Array, Procedure, and Dictionary nesting at exactly the configured maximum depth and one level beyond it.
- [ ] Exercise BOS as a child at depth `maxDepth-1` (accepted) and at depth `maxDepth` (rejected), varying the nesting kinds and depth limit.
- [ ] Assert successful boundary parses consume through EOF; over-depth failures report `maximum composite nesting depth exceeded` at the rejected opener/BOS token, return no partial Program, roll the cursor back to the outermost composite opener, restore depth, and preserve cached error identity.
- [ ] Keep production code unchanged unless a reproducible defect is found.
- [ ] Run gofmt, focused fuzz, `go test ./parser`, `go test ./...`, race, and vet when a runnable Go environment is available; do not claim unexecuted checks passed.
- [ ] Record Actions results independently; CI failures must not block the next increment.

## Completion

- Status: planned.
- Branch: main.
- Runtime verification: pending.
