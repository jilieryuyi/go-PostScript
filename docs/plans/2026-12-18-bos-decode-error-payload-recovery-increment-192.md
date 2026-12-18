# Increment 192 — BOS decode-error payload recovery

## Goal

Verify that a structurally malformed Binary Object Sequence (BOS) reports a lexical error without consuming its declared payload, so a caller can resume scanning deterministically from the first payload byte.

## Scope

- Add one table-driven test to the existing `lexer/lexer_test.go` BOS test group.
- Exercise BOS token types 128–131, including big-/little-endian sequence headers.
- Use a valid 3-byte normal header declaring an 8-byte sequence with only four payload bytes (`tail`). The top-level record count cannot fit, so BOS decoding must fail after the header while leaving the payload untouched.
- Assert the BOS error starts at offset 0, the next scan returns Name(`tail`) at offset 4, and EOF remains stable.
- Do not change production code unless the test reveals an actual contract violation.

## Checklist

- [ ] Add focused BOS recovery test in `lexer/lexer_test.go`; no new test file.
- [ ] Run gofmt on the touched Go file.
- [ ] Run focused BOS test and `go test ./...` if an execution environment is available.
- [ ] Run race/vet/coverage when practical; record unavailable commands honestly.
- [ ] Append the result to `docs/DEVELOPMENT_STATUS.md` and `docs/DEVELOPMENT_LOG.md`.
- [ ] Mark implementation complete only after the assertions are in place; keep test execution status separate.
- [ ] Commit all increment artifacts on `main`.

## Completion criteria

The four BOS token variants must all preserve the payload on decode failure and resume at the exact expected token/position. Test execution must not be claimed unless actual Go command output is available.
