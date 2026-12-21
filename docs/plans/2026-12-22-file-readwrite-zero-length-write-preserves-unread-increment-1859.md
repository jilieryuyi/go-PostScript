# Increment 1859 — zero-length Write preserves unread eligibility

## Goal
Specify and test that a zero-length Write is a no-op for the read-side pushback state of a shared ReadWrite File.

## Coverage
- Reuse the existing shared bytes.Buffer setup and keep the regression in object/object_test.go.
- Read one byte from a shared ReadWrite endpoint.
- Issue Write(nil) and verify it returns (0, nil).
- Verify the previously read byte remains eligible for UnreadByte and can be replayed exactly once.
- Verify the zero-length write does not append data or disturb subsequent stream position.
- Keep the test suite consolidated; no new test fixture/file.

## Progress
- [x] Add regression in `object/object_test.go` for zero-length Write preserving `UnreadByte` eligibility.
- [x] Fix `File.Write` to return immediately for an empty payload after access validation, preserving read-side state and avoiding an unnecessary underlying write.
- [ ] Run gofmt and focused/full Go tests.
- [ ] Run Race, configured Fuzz, Vet, coverage gates, and hosted CI; repair failures without stopping development.

Status: planned; implementation pending.
