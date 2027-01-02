# Parser nil / empty slice-clone fallback coverage increment 24 — 2026-12-18

> Target branch: `main`
> Scope: nil and zero-capacity payload handling in `cloneTokenValueWithSeen` when slice-region registries are nil.
> Test organization: extend the existing `parser/parser_test.go`; no additional test file.

## Work items

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P24-01 | Inspect nil payload guards and fallback allocation behavior | Completed (static) | Identify nil and zero-capacity cases in the direct helper path |
| P24-02 | Add typed-nil sequence and slice checks | Completed (code added) | Preserve typed nil payload types and nilness |
| P24-03 | Add non-nil zero-capacity slice checks | Completed (code added) | Preserve non-nil empty slices with zero length/capacity |
| P24-04 | Keep all tests in parser module file | Completed | Cases remain in `parser/parser_test.go` |
| P24-05 | Run parser/full tests and produce coverprofiles | Not completed | Requires a functioning Go runner |
| P24-06 | Archive plan and rolling records | Completed | Increment is recorded in project docs |

## Findings and change

- Directly invoking `cloneTokenValueWithSeen` with nil slice registries reaches the fallback implementation rather than the public registry-preparation path.
- Added a `nil and zero-capacity payloads` subtest to `TestCloneTokenValueWithoutSliceRegionRegistry`:
  - typed-nil `*BinaryObjectSequence`, `[]any`, and `[]byte` retain their dynamic types and nil values;
  - non-nil zero-capacity `[]any` and `[]byte` remain non-nil empty slices.
- No production parser behavior was changed. No new test file was created.

## Verification boundary

- The test change is committed to `main`; no Go execution is implied.
- Parser / Lexer tests, Race, Fuzz, Vet, and coverprofiles remain pending until a runner executes them. 100% statement coverage remains unmeasured and unaccepted.

### Increment 24 runner check

- Go CI #1409 (Run `50251578985`) and Runner Diagnostic #739 (Run `50251579163`) both completed with failure; the Jobs API returned `steps=null` and `logs_url=null` for both jobs.
- No checkout, Go setup, test command, or coverage artifact is evidenced. This is not a Go test result.
- No repeated retry was issued for the same no-step runner failure. P24-05 remains pending.
