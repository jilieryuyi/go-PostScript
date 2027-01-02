# Increment 333 — Dictionary copy operator alias, self-copy, and failure atomicity

## Goal
Complete VM-level coverage for PostScript dictionary `copy` by connecting the object-layer CopyFrom contract to operand-stack behavior.

## Audit
- `operatorCopy` identifies dictionary copy when either operand is DictionaryKind, requires both operands to be dictionaries, validates payloads, delegates to Dictionary.CopyFrom, and only then replaces the two operands with the destination result.
- Dictionary.CopyFrom already enforces destination ReadWrite and source readability, supports ReadOnly sources, handles self-copy after permission checks, deduplicates canonical aliases, and builds a candidate before capacity validation.
- Existing VM tests cover basic replacement, several permission failures, and capacity failure, but do not fully cover canonical aliases, self-copy permissions, ReadOnly source success, exact-capacity alias merging, or the complete failure-state matrix.

## Scope
- Add tests only to existing vm/vm_test.go.
- Verify alias-aware replacement and destination identity/result-stack shape.
- Verify self-copy under all access modes and ReadOnly source success.
- Verify full-capacity destination succeeds when source aliases replace existing keys, but genuine additional keys fail atomically.
- Verify malformed dictionary payloads and mixed dictionary/non-dictionary operands fail without consuming operands.
- No production changes unless a regression test reveals a defect.

## Checklist
- [x] Audit operatorCopy, Dictionary.CopyFrom, and existing VM dictionary-copy tests.
- [x] Add alias replacement, ReadOnly source, and self-copy access matrix tests in existing vm/vm_test.go.
- [x] Add full-capacity alias merge and genuine-overflow atomicity tests.
- [x] Add malformed payload and mixed operand atomicity tests.
- [ ] Run gofmt, focused tests, and go test ./...; not executed, validation remains unverified.
- [x] Update plan, DEVELOPMENT_STATUS.md, and DEVELOPMENT_LOG.md.
- [x] Inspect CI runs; Go CI and Runner Diagnostic failed, and both jobs returned no steps/logs.

## Validation targets
- Successful copy leaves exactly one operand: the original destination dictionary object.
- ReadOnly source is accepted; restricted source/destination combinations are rejected.
- Self-copy is successful only when both source-read and destination-write permissions allow it.
- Canonical aliases replace existing keys without consuming extra capacity; truly new keys over capacity fail.
- Every failed dictionary copy preserves operand stack and destination entries.
