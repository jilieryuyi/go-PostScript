# Parser slice-clone fallback coverage increment 22 — 2026-12-18

> Target branch: `main`
> Scope: `parser.cloneTokenValueWithSeen` fallback cloning paths for `[]any` and `[]byte` when slice-region registries are nil.
> Test organization: extend `parser/parser_test.go`; do not create another test file.

## Work items

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P22-01 | Inspect clone fallback branches and existing test reachability | Completed (static) | Identify fallback branches not reached by the normal public clone setup |
| P22-02 | Add focused regression coverage for nil slice-region registries | Completed (code added) | Exercise detached `[]any`, nested `[]byte`, and direct `[]byte` cloning |
| P22-03 | Keep parser tests consolidated | Completed | All cases remain in `parser/parser_test.go` |
| P22-04 | Run parser/full Go tests and collect independent coverprofiles | Not completed | Requires an actual Go runner; no result is inferred from source inspection |
| P22-05 | Archive plan, status, log, and coverage notes | Completed | Rolling documents reference this increment |

## Findings and change

- `cloneTokenValueWithSeen` has fallback paths for `[]any` and `[]byte` when the slice-region registries are nil. The public `cloneTokenValue` path prepares registries first, so these defensive fallback paths were not directly exercised by the existing focused tests.
- Added `TestCloneTokenValueWithoutSliceRegionRegistry` with subtests for interface-slice cloning (including a nested byte slice) and direct byte-slice cloning.
- Assertions verify content, length/capacity preservation for byte slices, and detachment from caller-owned backing storage.
- No production parser behavior was changed; no new test file was created.

## Verification boundary

- GitHub accepted the test-file update; the new test and normalized spacing were read back from `main`.
- Go execution, race, fuzz, vet, and coverage remain unverified. Go CI #1407 and Runner Diagnostic #721 both completed failure with `steps=null` and `logs_url=null`; neither job entered checkout or executed a Go command.
- Lexer / Parser 100% statement coverage remains unmeasured and is not marked complete.

### Rerun attempt 2

- Retried Go CI #1407 and Runner Diagnostic #721. Both jobs again completed with failure and no steps/logs URL.
- The retry still produced no Go execution evidence or coverage artifacts; P22-04 remains pending.
