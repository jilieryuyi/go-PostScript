# Increment 328 — Dictionary CopyFrom duplicate-key normalization

## Goal
Make CopyFrom robust when a readable source contains duplicate keys that are equivalent under current PostScript dictionary semantics, including string/name aliases and integer/real aliases.

## Audit finding
CopyFrom currently counts every source key that does not match the original destination as an additional slot. It does not account for equivalent keys earlier in the same source snapshot. A source containing two equivalent entries can therefore be rejected for insufficient capacity even though it contributes only one logical key. Its mutation pass also relies on the same unnormalized source list.

## Scope
- Keep all tests in object/object_test.go.
- Add regression tests using same-package source entry construction to model duplicate/legacy serialized internal states that public Put would already normalize.
- Verify duplicate string/name and integer/real aliases count once.
- Verify first insertion position is retained and the last source value wins, matching sequential Put replacement semantics.
- Verify a destination with no spare capacity can still accept source aliases that replace an existing key.
- Refactor CopyFrom to construct a normalized candidate snapshot before capacity validation and commit it only after all checks succeed.
- Preserve destination-only entries and source/destination storage independence.
- Do not expand supported composite key types or alter public APIs.

## Checklist
- [x] Inspect CopyFrom preflight and mutation phases; identify source-local duplicate undercounting.
- [x] Add tests for source-local name and numeric aliases, insertion order, last-write-wins, and full-capacity alias merge in existing object/object_test.go.
- [x] Normalize/deduplicate a detached source snapshot before capacity calculation.
- [x] Merge into a detached destination candidate and assign only after successful validation.
- [ ] Run gofmt, focused object tests, and go test ./...; not executed. CI jobs exposed no steps/logs and local repository retrieval remains unavailable; runtime validation is unverified.
- [x] Update plan, development status, and development log with implementation outcome and CI diagnosis.

## Validation
- Equivalent source keys consume one slot, not one slot per representation.
- First occurrence determines key position; later equivalent entries replace its value.
- Destination-only entries remain in their original positions.
- Capacity errors and malformed source keys leave destination unchanged.
