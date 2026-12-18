# Increment 455 — String arbitrary-byte round-trip semantics

## Goal
Lock down the PostScript String byte-sequence contract: NUL bytes and bytes that are not valid UTF-8 must survive construction, Text conversion, slicing, and mutation without normalization.

## Scope
- Add one focused regression test to `object/object_test.go`; do not create a new test file.
- Cover a payload containing NUL, ASCII control/high bytes, and invalid UTF-8 byte sequences.
- Verify NewString and StringFromText preserve exact bytes.
- Verify Text round-trips the original byte sequence through Go string conversion.
- Verify Slice uses byte offsets, shares storage, and preserves arbitrary bytes after mutation.
- Verify Bytes returns a detached snapshot.
- No production changes unless a concrete defect is demonstrated.

## Checklist
- [x] Inspect String implementation and existing byte-length, mutation, slice, and snapshot tests.
- [x] Confirm Text is a direct byte-to-string conversion and String is byte-oriented.
- [x] Archive this incremental plan.
- [ ] Add arbitrary-byte round-trip regression coverage.
- [ ] Run gofmt, focused object tests, and go test ./...; record actual outcomes.
- [ ] Inspect push Go CI and Runner Diagnostic; CI failure does not block development.
- [ ] Update DEVELOPMENT_STATUS.md and DEVELOPMENT_LOG.md.

## Test organization
Append one focused test to `object/object_test.go`, keeping all object-model tests in the existing module test file.

## Validation policy
Do not report tests passed unless executed. Distinguish local validation from CI outcomes. CI infrastructure failures do not block the next development increment.
