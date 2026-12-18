# Increment 387 — VM Dictionary operators encoded-name lifecycle

## Goal
Exercise `get`, `put`, `known`, and `undef` as one end-to-end dictionary lifecycle using multiple representations of one PLRM EncodedName identity.

## Audit
- Increment 385 covered `copy` with EncodedName dictionary keys.
- Increment 386 covered `known` and `where` lookup aliases and nested scope behavior.
- Existing VM tests separately cover dictionary access errors, capacity failures, operand preservation, and undef/put capacity reuse.
- Remaining integration gap: a single key's identity remains stable across get, update through canonical spelling, known, undef through another encoding form, and reinsertion.

## Scope
- Add one lifecycle test to existing `vm/vm_test.go`; no new test file.
- Use PLRM index 42 (`currentshared`) in literal and executable EncodedName forms plus ordinary LiteralName.
- Verify get through each alias, put through canonical name without duplicate entry, undef through EncodedName, known after deletion, and reinsertion into the vacated one-entry dictionary.
- Assert resulting values, dictionary entry counts, and operator operand consumption.
- No production changes unless the regression exposes a defect.

## Checklist
- [x] Inspect latest main, dictionary operator implementations, and existing lifecycle/access/capacity tests.
- [x] Add combined get/put/known/undef EncodedName lifecycle regression to existing VM test file.
- [x] Verify all aliases resolve to the same key before and after updates.
- [x] Verify undef removes the key for all aliases and put reuses the freed capacity.
- [x] Keep tests in vm/vm_test.go; no production changes or new test files.
- [ ] Run gofmt, focused VM tests, and go test ./...; execution is not available through the GitHub repository connector.
- [x] Update cumulative plan, status, log, and standalone increment archive.
- [ ] Inspect push CI; infrastructure failures remain non-blocking.

## Validation targets
- One encoded key remains exactly one dictionary entry across alias updates.
- get returns the same value through literal, executable, and canonical representations.
- undef through encoded literal removes the key for all aliases.
- put after undef reinserts successfully into capacity one.
- Every operator leaves the expected operand stack state.
