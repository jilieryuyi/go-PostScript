# Increment 927 — mixed empty-composite source spans and nesting boundaries

## Goal
Strengthen Parser source-span invariants for empty Array, Procedure, and Dictionary nodes when mixed and nested, including surrounding top-level siblings.

## Scope
- Add one focused regression to the existing `parser/parser_test.go`; do not create a new test file.
- Parse a source containing top-level integer siblings, an Array with empty Procedure and Dictionary children, and a Procedure with empty Array and Dictionary children.
- Compare composite AST nodes in preorder with the corresponding opening delimiter tokens from the Lexer.
- Assert exact token identity and source spans, node kinds, executable/literal flags, empty child lists, root ordering, and final parser cursor/depth.
- No production changes unless a concrete defect is exposed.

## Checklist
- [x] Inspect Increment 926 and existing empty nested composite coverage.
- [x] Add `TestParseMixedEmptyCompositeSourceSpansAcrossNesting` to `parser/parser_test.go`; no new test file or production-code change.
- [x] Review expected preorder delimiter mapping and byte offsets; compare AST preorder with Lexer opening tokens and verify exact source slices.
- [ ] Update `docs/DEVELOPMENT_PLAN.md`, this plan, `docs/DEVELOPMENT_STATUS.md`, and `docs/DEVELOPMENT_LOG.md` incrementally.
- [x] Checked push CI metadata: Go CI #2820 and Runner Diagnostic #2434 failed; both jobs returned `steps=null` and `logs_url=null`, so root cause is unknown. CI failure did not block progress.
- [ ] Run gofmt, focused Parser tests, `go test ./...`, race, vet, and coverage when a Go execution environment is available.

## Validation constraints
Do not claim test execution or coverage without actual results. CI failures and unavailable runners do not block the next increment.
