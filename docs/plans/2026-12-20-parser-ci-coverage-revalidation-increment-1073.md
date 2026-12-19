# Increment 1073 — Parser CI and coverage revalidation

Date: 2026-12-20
Branch: `main`

## Goal
Continue Parser hardening without treating the GitHub Actions runner backlog as a code failure. Revalidate the recently corrected BOS fixtures and the Parser coverage improvement as soon as a runner produces an actual result.

## Findings
- The current `main` head is `6bdc068260791f7de7396da3409c0c49b39e4845`.
- Go CI run 3172 for code commit `f05858e70ff0505e97954b96ecf92f76ed4770e2` is still pending and currently has no allocated jobs.
- Runner Diagnostic run 2786 is queued; its single validation job is queued and has no logs yet.
- Earlier Go CI runs in this sequence were cancelled before execution. Their archived diagnostics were useful for correcting fixtures, but they are not evidence that the current code passes.
- Parser regression tests remain consolidated in `parser/parser_test.go`; Lexer regression tests remain consolidated in `lexer/lexer_test.go`.

## Tasks
- [x] Inspect the current `main` head, latest commits, and recent Go CI / Runner Diagnostic states.
- [x] Confirm that run 3172 has no allocated Go CI jobs and run 2786 has only a queued diagnostic job.
- [x] Review the corrected sibling-cycle test graph and the path-map cleanup implementation; retain the test in the existing Parser test file.
- [x] Archive this incremental plan before further changes.
- [ ] Keep increment 1072's fresh test verification explicitly pending until a runner executes.
- [ ] When CI starts, inspect every Go CI job and its logs; fix real failures in the existing module test file(s), without adding one-file test files.
- [ ] Re-check Parser statement coverage, including the ResolverPanicError nil-receiver branch previously identified as the sole uncovered Parser statement.
- [ ] Run or obtain focused Parser tests, full tests, race, vet, fuzz smoke tests, and coverage; record only observed results.
- [ ] Update the master plan, status, and development log with exact commit/run links and pass/fail/pending states.

## Acceptance criteria
- No test or coverage pass is claimed without an executed result.
- CI runner queue/cancellation is recorded separately from code/test failure.
- Parser and Lexer test organization remains consolidated.
