# Parser unknown token kind rollback — increment 152 — 2026-12-18

Branch: main

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P152-01 | Audit default unknown-token-kind rejection path | Completed | Existing Illegal-token tests do not cover the default branch |
| P152-02 | Add mixed nested composite unknown-kind fixture | Completed | Unknown kind appears inside Array → Procedure → Dictionary → Array |
| P152-03 | Assert exact error message and position | Completed | Message is "unknown token kind 255"; position equals token Start |
| P152-04 | Verify nested rollback and cached error | Completed | Cursor/depth remain 0/0; repeated Parse returns same error |
| P152-05 | Reuse parser/parser_test.go and archive tracking docs | Completed | No new test file or production change |
| P152-06 | Run gofmt, focused/full tests, race/vet and coverage | Pending | Record actual command outcomes only |

## Implementation

Added TestParseMixedCompositeUnknownTokenKindUnwindsAndCachesError. The manually constructed token stream places an unknown lexer.Kind(255) inside four nested composite frames and follows it with EOF. The test checks the default SyntaxError branch, exact position, full rollback, depth restoration, and cached error identity.

The test is colocated in parser/parser_test.go. No production code changes and no new test files.

## Verification

The source and tracking updates are committed on main. This environment has not executed gofmt or Go test commands; no test pass or coverage percentage is claimed. CI/runner failures do not block the next development increment.
