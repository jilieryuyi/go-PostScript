# Increment 200 — BOS array-reference integer and empty-range boundaries

## Goal

Exercise BOS array-reference arithmetic at the wire-format integer limits and verify the specified empty-array behavior, across all four token encodings.

## Scope

- Add one table-driven test to existing `lexer/lexer_test.go`; no new test file.
- Cover token types 128–131 with extended headers.
- Valid: empty array with a maximal ignored value field; verify it decodes to the zero `BinaryArrayReference`.
- Valid: empty and non-empty array references coexist; verify the non-empty reference still targets the intended final Integer record.
- Invalid: non-empty array with maximum uint16 length, proving range validation uses the complete length.
- Invalid: aligned maximum-near-uint32 offset (0xfffffff8), proving out-of-range detection without arithmetic wraparound.
- Invalid: maximum uint32 offset (0xffffffff), proving alignment rejection is deterministic.
- For errors, assert BOS-start error position and cursor retention at offset 8.
- No production change unless a defect is demonstrated.

## Checklist

- [x] Add focused four-encoding arithmetic/empty-range test.
- [ ] Run gofmt and focused test if Go execution is available.
- [ ] Run `go test ./...`; record actual output or environment limitation.
- [x] Update development plan, status, and log.
- [x] Record CI evidence separately; infrastructure failure does not block progress.
- [x] Commit all increment artifacts on `main`.

## Completion criteria

Empty references ignore their value field, mixed empty/non-empty references preserve the valid target, and all malformed extreme values fail deterministically without integer wraparound or consuming payload after the extended header. No test pass is claimed without actual Go command output.


## CI evidence

- Runner Diagnostic Run `50316984980` (#1365), Job `155209518210`, and Go CI Run `50316985219` (#1751), Job `155209519956`, completed as failure with empty step lists.
- No Go command output is available. Formatting and test execution remain unverified; no pass is claimed.
