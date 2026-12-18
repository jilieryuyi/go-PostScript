# Parser slice-clone capacity-tail coverage increment 23 — 2026-12-18

> Target branch: `main`
> Scope: verify full-capacity cloning in the nil slice-region registry fallback paths.
> Test organization: extend the existing `parser/parser_test.go`; do not create another test file.

## Work items

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P23-01 | Review capacity-vs-length behavior in both fallback branches | Completed (static) | Confirm clone copies through `cap(slice)`, not only `len(slice)` |
| P23-02 | Add `[]any` capacity-tail regression test | Completed (code added) | Hidden capacity-tail interface element and nested byte slice are detached |
| P23-03 | Add `[]byte` capacity-tail regression test | Completed (code added) | Capacity tail is retained and detached |
| P23-04 | Keep parser tests consolidated | Completed | All cases remain in `parser/parser_test.go` |
| P23-05 | Run parser/full tests and collect coverprofiles | Not completed | Requires a working Go runner |
| P23-06 | Archive plan and rolling status documents | Completed | This increment is referenced by project records |

## Findings and change

- Both fallback branches allocate with the original length and capacity, then copy/clone the full capacity range.
- The previous increment exercised only slices whose length equaled capacity. Added two subtests to `TestCloneTokenValueWithoutSliceRegionRegistry`:
  - `interface slice capacity tail`: verifies len/cap preservation, recursively cloned nested bytes stored beyond the visible length, and detachment of a hidden interface element.
  - `byte slice capacity tail`: verifies the hidden byte tail remains present and does not alias caller storage.
- No production code was changed and no test file was added.

## Verification boundary

- The test update is committed to `main`; this is source-control evidence only.
- Go execution, race, fuzz, vet, and coverprofiles remain unverified. Do not mark the 100% Lexer / Parser coverage goal complete without actual reports.
