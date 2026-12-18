# Increment 365 — Dictionary snapshot stability across copy and key lifecycle

## Goal
Extend the Dictionary.Entries snapshot contract across multiple structural mutation epochs. Existing coverage checks detached snapshots against direct caller mutation and basic Put/Delete activity; this increment verifies snapshots remain stable across CopyFrom, deletion, and reinsertion while insertion order changes.

## Checklist
- [x] Audit existing Dictionary snapshot, CopyFrom, Delete, and reinsertion tests to avoid duplicating assertions.
- [x] Add one grouped test to the existing object/object_test.go; create no new test file.
- [x] Capture snapshots before CopyFrom, after CopyFrom, and after Delete/reinsert.
- [x] Verify each snapshot retains its own key/value contents and insertion order after later mutations.
- [x] Verify caller mutation and append on an older snapshot do not affect later snapshots or the live dictionary.
- [x] Keep the test in the existing object module test file.
- [ ] Run gofmt, focused Dictionary tests, and go test ./...; runtime validation remains unverified in this environment.
- [x] Record current CI runner failures as infrastructure failures only; do not block the next increment.
- [x] CI Go run 50376851441 and Runner Diagnostic run 50376850749 both failed with runner_id=0, empty runner_name, and steps=[]; no test command ran. Classified as runner infrastructure failure, not a code-test result.

## Scope
Test-only increment. No production behavior change is justified by the source audit. CI runner failures do not block development.
