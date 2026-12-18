# Multi-node BOS cycle metadata preservation — Increment 167

Date: 2026-12-18
Branch: main

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P167-01 | Review existing BOS cycle metadata tests and materializer behavior | Completed | Select multi-node cycle as distinct from existing self-cycle coverage |
| P167-02 | Add multi-node cycle metadata regression | Completed | Verify object-specific executable flags on each expanded node and cycle closure |
| P167-03 | Verify token provenance | Completed | Every node retains ArrayStart kind, source Start/End positions, and its own BinaryArrayReference payload |
| P167-04 | Verify reference-path cleanup | Completed | Caller-provided path map is empty after successful traversal |
| P167-05 | Keep tests colocated | Completed | Reuse parser/parser_test.go; no new test file |
| P167-06 | Archive incremental plan and status | Pending | Commit plan and update DEVELOPMENT_STATUS |
| P167-07 | Run Go formatting and validation | Pending | Execute gofmt, focused/full tests, race/vet and coverage in a Go-enabled environment |

## Regression coverage

Added `TestBinaryObjectNodeMultiNodeCyclePreservesPerNodeMetadata`:
- Three distinct Type 9 records form a cycle: 0 -> 1 -> 2 -> 0.
- Their Executable flags are false, true, false respectively.
- The closing node is a second materialization of record 0 and must preserve record 0's false flag.
- All materialized nodes must retain the supplied token span, ArrayStart token kind, and their own array-reference payload.
- The traversal's path map must be empty after successful completion.

## Scope

No production code changes and no new test files. This targets multi-node cycle metadata, rather than duplicating the existing self-cycle test.

## Verification

Test commit: 78e6650e0672a94800a1a4be35b08052169d43a3.

The GitHub integration can commit and inspect repository contents but did not execute Go commands. Formatting, focused/full tests, race/vet, and coverage remain pending. No CI success or 100% coverage is claimed.
