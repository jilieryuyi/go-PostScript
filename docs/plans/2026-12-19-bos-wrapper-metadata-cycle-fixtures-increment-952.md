# Remaining BOS wrapper, metadata-copy, and cycle-boundary fuzz contracts — Increment 952

## Evidence

CI #2508 (commit `d1701e2`) confirms earlier BOS source-order and late-reference fixture issues are no longer the reported blockers, but exposes related BOS test-contract defects:
- Scalar payload matrix, top-level-count boundary, and executable-flag matrix expect BOS top-level objects flattened into Program.Nodes; Parser returns one BOS ArrayNode wrapper whose Children are those roots.
- Nested binary-array fuzz fixtures omit each array reference record's `Length` metadata, so the parser correctly rejects them before depth assertions.
- Sequence envelope test compares the returned token payload pointer to the caller's original pointer, but Parser construction detaches/clones token payloads; compare content/metadata instead.
- Shared-cycle ASCII/BOS fixture still places EOF at offset 900 before closing delimiters starting at 1100.

## Scope

- Align the three matrix/boundary tests with the BOS wrapper representation.
- Add matching `Length: 1` to nested-array reference records.
- Compare cloned BOS payload content using `reflect.DeepEqual`, not pointer identity.
- Place cycle EOF after all closing-token spans.
- Edit only existing `parser/parser_test.go`; no production behavior changes.

## Checklist

- [x] Inspect CI #2508 diagnostics and identify common BOS wrapper/metadata fixture causes.
- [x] Archive plan before implementation.
- [ ] Correct wrapper expectations and payload-copy assertion.
- [ ] Correct nested reference Length metadata and cycle EOF position.
- [ ] Update plan/status/log and inspect next CI.

## Acceptance

BOS tests exercise the parser's detached wrapper representation and valid reference metadata; cycle token streams have monotonic source spans and EOF is final. Production validation remains strict.
