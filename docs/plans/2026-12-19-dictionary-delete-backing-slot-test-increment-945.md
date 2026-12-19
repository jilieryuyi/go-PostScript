# Dictionary delete backing-slot regression test repair — Increment 945

## Evidence

Go CI #2882 panics in `object.TestDictionaryDeleteCompactsEntriesAndClearsVacatedSlots` at `object/object_test.go:4430`. The test indexes `dictionary.entries[len(dictionary.entries)]` after Delete has correctly shortened the slice. The implementation clears the old last slot before reslicing, but the test must reslice to capacity to inspect that backing slot.

## Scope

- Update the three vacated-slot assertions in the existing `object/object_test.go` to inspect `entries[:cap(entries)][len(entries)]`.
- Do not change Dictionary.Delete production behavior.
- Keep tests for the same object module together.

## Checklist

- [x] Inspect CI panic and confirm test indexing bug.
- [x] Archive plan before implementation.
- [x] Corrected all four backing-slot assertions to reslice to capacity before inspecting the cleared slot.
- [x] Updated status/log; CI #2886 is running for the code commit: formatting passed; the test step failed; coverage gate failed; race/fuzz/vet remain pending. The failure log is not yet retrievable while the run is active.

## Acceptance

The regression test inspects the cleared backing-array slot without indexing beyond the current slice length; Delete implementation remains unchanged.
