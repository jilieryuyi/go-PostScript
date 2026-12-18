# BOS input snapshot isolation — Increment 164

Date: 2026-12-18
Branch: main

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P164-01 | Audit Parser.New BOS graph cloning | Completed | New captures a detached BinaryObjectSequence graph |
| P164-02 | Verify nested reference snapshot | Completed | Mutating the caller's root reference after New does not alter parsed structure |
| P164-03 | Verify referenced payload snapshot | Completed | Mutating a referenced object's type and value after New does not alter the parser AST |
| P164-04 | Verify caller graph is not mutated by Parse | Completed | Caller mutations remain intact after Parse |
| P164-05 | Keep tests colocated | Completed | Reuse parser/parser_test.go; no new test file |
| P164-06 | Archive incremental plan and status | Pending | Commit plan and development status on main |
| P164-07 | Run Go formatting and validation | Pending | Execute gofmt, focused/full tests, race/vet and coverage in a Go-enabled environment |

## Findings

Parser.New copies the token slice and clones reachable mutable payloads with a graph context. For BOS, the sequence pointer is cloned once and its object payloads are cloned recursively. The regression test checks the observable snapshot guarantee across both a reference record and its referenced leaf.

## Regression coverage

Added `TestNewBOSInputSnapshotIsolatedFromCallerMutation` to `parser/parser_test.go`:
- Construct Parser from a BOS sequence with a nested Type 9 reference to integer 41.
- Mutate the original caller-owned reference, leaf value, and leaf type after New.
- Verify Parse still returns the original one-child array containing integer 41.
- Verify Parse does not revert or otherwise mutate the caller's changed values.
- No new test file and no production code changes.

## Verification

Test commit: 9021bff1aaf43726edb31b33eceee0d6bbca63de.

The GitHub integration can commit and inspect files but did not execute Go commands. Formatting, focused/full tests, race/vet, and coverage remain pending. No CI success or 100% coverage is claimed.
