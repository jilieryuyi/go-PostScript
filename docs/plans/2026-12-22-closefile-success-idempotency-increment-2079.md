# Increment 2079 — successful closefile idempotency and stack preservation

## Finding
The existing successful closefile integration test verified that the file became closed, but did not preserve a lower stack operand or verify that executing closefile again on the same terminally closed file avoids a second underlying Close call.

## Change
- Extended the existing `TestFileReadWriteAndClosefileOperators` in `vm/vm_test.go`.
- Attach a counting closer to the write-only file.
- Place a sentinel below the file operand and assert successful closefile consumes only the file operand.
- Push the same file again and execute closefile a second time.
- Assert the sentinel remains and the underlying closer was called exactly once.

## Validation
- [x] Regression assertions added to the existing grouped VM file-operator test.
- [x] No new test file; no production code change.
- [ ] Focused/full Go tests, Race, configured Fuzz, Vet, coverage, and hosted CI remain pending.
- Source commit: `4467dc1f12e77874387c75e54232ad91a30dd91f`.
- Previous CI run #5560 for commit `26c7045b66082a87e581200545c5754f33c02453` remains queued; its test job has no Runner steps. No run was returned yet for this source commit.

## Status
Regression authoring complete; runtime and hosted validation pending.
