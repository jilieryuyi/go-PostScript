# Parser binary-sequence fallback graph-clone coverage increment 25 — 2026-12-18

> Target branch: `main`
> Scope: direct fallback cloning of binary object sequences with capacity-tail records and recursive references.
> Test organization: extend the existing `parser/parser_test.go`; do not create another test file.

## Work items

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P25-01 | Inspect binary-sequence clone branch and its graph registry | Completed (static) | Confirm registry insertion precedes recursive object traversal |
| P25-02 | Add direct fallback test for sequence identity and capacity tail | Completed (code added) | Verify distinct clone, shared clone identity, and full object capacity |
| P25-03 | Verify nested mutable payload detachment | Completed (code added) | Mutating cloned byte payload does not mutate source |
| P25-04 | Verify recursive sequence back-reference | Completed (code added) | Capacity-tail object graph points back to the cloned sequence |
| P25-05 | Keep Parser tests consolidated | Completed | All cases remain in `parser/parser_test.go` |
| P25-06 | Run Parser/full tests and generate coverprofiles | Not completed | Requires actual Go test execution |
| P25-07 | Archive plan and rolling records | Completed | This increment is referenced by project docs |

## Change

Extended `TestCloneTokenValueWithoutSliceRegionRegistry` with `binary sequence identity and capacity tail`:
- Builds a binary object sequence with `len(Objects)=1` and `cap(Objects)=2`.
- Places a nested mutable byte payload in the visible object and a recursive interface-slice back-reference in the capacity tail.
- Calls the nil-slice-registry fallback directly.
- Checks the clone is distinct, repeated references reuse the same cloned sequence, capacity-tail records are retained, nested bytes are detached, and the recursive graph points to the cloned sequence.

No production code changed and no additional test file was created.

## Verification boundary

The test code is committed to `main`, but no Go execution is implied. Parser / Lexer tests, Race, Fuzz, Vet, and coverage reports remain pending. 100% statement coverage remains unmeasured and unaccepted.

### Increment 25 runner check

- Go CI #1410 (Run `50251858609`) and Runner Diagnostic #749 (Run `50251858559`) both failed with no job steps and no job logs (`steps=null`, `logs_url=null`).
- There is no evidence checkout, Go setup, tests, or coverage commands ran. This is a runner startup failure, not a source test result.
- No retry was issued for these no-step jobs. P25-06 remains pending.
