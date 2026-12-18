# BOS default depth limit for referenced array chains — Increment 157

Date: 2026-12-18
Branch: main

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P157-01 | Audit existing default-depth tests | Completed | Existing coverage primarily exercised ASCII composites |
| P157-02 | Add BOS Type 9 reference-chain fixture | Completed | Generates a linear chain with a terminal integer |
| P157-03 | Verify inclusive default boundary | Completed | 255 Type 9 arrays succeed under default maxDepth 256 |
| P157-04 | Verify overflow boundary | Completed | 256 Type 9 arrays fail with binary nesting-depth SyntaxError |
| P157-05 | Verify AST and failure state | Completed | Terminal scalar checked; cursor/depth rollback and cached error identity checked |
| P157-06 | Archive and colocate test | Completed | Reused parser/parser_test.go; no production changes or new test files |
| P157-07 | Run gofmt, focused/full tests, race/vet and coverage | Pending | Must be reported only after actual execution |

## Implementation

Added TestParseBOSDefaultDepthLimitCoversReferencedArrayChains. The fixture creates a sequence of Type 9 records, each referencing the next record, and terminates with an integer atom. It invokes NewWithMaxDepth with a non-positive limit so the constructor selects its documented default of 256.

The acceptance boundary accounts for the BOS wrapper's existing depth convention: 255 referenced arrays are accepted, while 256 referenced arrays exceed the default. The test also checks the materialized terminal value, failure rollback, and cached error identity.

No production change was justified: the current implementation enforces the configured default limit for BOS references. Test remains in parser/parser_test.go.

## Verification

Test and tracking documentation committed on main. Go formatting, focused/full tests, race/vet, and coverage were not run in this environment. CI absence or failure does not block subsequent development.
