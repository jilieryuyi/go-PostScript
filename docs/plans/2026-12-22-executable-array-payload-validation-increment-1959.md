# Increment 1959 — Executable array payload validation

## Scope
Close the ordinary executable-array scheduling gap corresponding to the explicit-exec validation fixed in Increment 1957.

## Changes
- Keep non-nil inline Children (including empty slices) as valid inline array payloads.
- Reject executable ArrayKind objects that have neither inline Children nor a valid backing *object.Array.
- Verify the malformed object is restored to the operand stack after scheduling failure, pending execution state is cleared, and the interpreter remains reusable.
- Add regression coverage to the existing vm/vm_test.go.

## Acceptance / progress
- [x] Audit scheduleObject and identify the nil-payload path that silently expands to zero objects.
- [x] Reject nil payloads without conflating them with valid empty inline arrays.
- [x] Add malformed executable-array failure and interpreter-reuse regression coverage.
- [x] Preserve existing consolidated VM test file; no new test file.
- [ ] gofmt and focused/full Go tests.
- [ ] Race, configured Fuzz, Vet, and Lexer/Parser coverage gates.
- [ ] Hosted CI acceptance; inspect and repair failures.

## Status
Implementation and regression coverage committed to main. Validation remains pending hosted CI; local Go test execution is not claimed.
