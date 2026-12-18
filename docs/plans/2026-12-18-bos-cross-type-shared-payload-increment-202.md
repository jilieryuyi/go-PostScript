# Increment 202 — BOS cross-type shared name/string payload

## Goal

Verify that a BOS Name and String object can reference the same byte range in the shared trailing data area, and that the record-region boundary is derived consistently across object types and all four BOS encodings.

## Scope

- Add one table-driven test to the existing `lexer/lexer_test.go`.
- Build two object records: a literal Name and a String, both referencing the same three-byte payload.
- Exercise token types 128–131 (big/little endian and native-real variants).
- Assert object types, decoded values, metadata, BOS token end position, and EOF position.
- Do not add production changes unless a concrete defect is demonstrated.
- Do not create a new test file.

## Checklist

- [x] Review Increment 201 and existing name-only / string-only shared-payload coverage.
- [x] Archive this incremental plan before implementation.
- [x] Add cross-type shared-range test to existing Lexer test file.
- [x] Update development status and development log.
- [ ] Run gofmt and focused/full tests if a Go execution environment is available; otherwise record the exact limitation.
- [x] Inspect CI workflow runs and combined status; no workflow run or status checks were returned.

## Verification status

- Test and documentation changes are committed on `main`.
- No Go execution output is available in this session; gofmt and all test/race/vet/coverage commands remain unverified.
- Push workflow lookup returned no runs and the commit combined status contained no checks. This is not evidence of a passing test run.

## Completion criteria

All four BOS encodings decode both objects from the same valid payload range without shifting the data-region boundary or consuming bytes beyond the declared BOS size. Test execution must be explicitly marked unverified unless actual Go command output is available.
