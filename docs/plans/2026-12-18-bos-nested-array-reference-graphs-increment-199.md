# Increment 199 — BOS nested and cyclic array-reference graph integrity

## Goal

Verify that BOS decoding preserves nested, self-referential, mutually cyclic, and shared array-reference graphs as flat record references, and validates references in subsidiary (non-top-level) records.

## Scope

- Add one table-driven test to the existing `lexer/lexer_test.go`.
- Cover token types 128–131 with extended headers.
- Valid graph: three nested array references ending at an Integer record; assert every stored offset/length and terminal value.
- Valid graph: self-reference to record zero.
- Valid graph: mutual cycle between two array records.
- Invalid graph: a subsidiary array record (outside the top-level prefix) points beyond the record region; verify rejection and header-only cursor consumption.
- Preserve the implementation's flat-reference model: tests inspect `BinaryArrayReference` values and do not assume eager recursive expansion or cycle traversal.
- No production changes unless a defect is demonstrated; no new test file.

## Checklist

- [x] Add focused graph-integrity regression test for all four encodings.
- [ ] Run gofmt and focused test if Go execution is available.
- [ ] Run `go test ./...`; record actual output or environment limitation.
- [x] Update development plan, status, and log.
- [x] Record CI evidence separately; infrastructure failure does not block progress.
- [x] Commit all increment artifacts on `main`.

## Completion criteria

Nested and cyclic graphs retain their exact flat references for all encodings, and malformed subsidiary references are rejected deterministically without consuming payload after the extended header. No test pass is claimed without actual Go command output.


## CI evidence

- Go CI Run `50316626057` (#1750), Job `155208282684`, and Runner Diagnostic Run `50316626278` (#1364), Job `155208283324`, completed as failure with empty step lists.
- No Go command output is available. Formatting and test execution remain unverified; no pass is claimed.
