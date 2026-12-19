# Increment 1195 — Restore actionable Parser/Lexer coverage evidence

- Branch: `main`
- Status: Blocked on GitHub Actions runner allocation; no speculative code changes
- Goal: obtain real Parser and Lexer coverage profiles before selecting the next language-coverage patch.
- [x] Re-read the repository coverage policy and CI recovery runbook.
- [x] Confirm the canonical Go CI workflow includes formatting, full tests, separate Lexer/Parser profiles, 100.0% gates, race, fuzz, and vet.
- [x] Confirm the focused Parser/Lexer Coverage workflow is available through `workflow_dispatch`.
- [x] Inspect Go CI run `50550066755` (#3299): Pending, zero jobs, no artifacts.
- [x] Inspect the code commit `94c3ac935d65a85be86b5f66ad2229230d21f9f6`: no job allocation or test output is available.
- [x] Confirm the connected GitHub integration exposes run/job inspection and reruns for existing failed jobs, but no workflow-dispatch action; no failed job exists to rerun.
- [ ] An authorized repository operator manually dispatches Go CI on `main` (and focused Parser/Lexer Coverage if needed).
- [ ] Capture the new run ID, runner startup, job logs, and `parser.cover` / `lexer.cover` artifacts.
- [ ] Run `go tool cover -func` against both profiles and select the next tests from actual uncovered statements.
- [ ] Preserve both 100.0% statement-coverage gates; do not infer or fabricate coverage percentages.

## Scope

CI/coverage evidence recovery only. No parser or lexer test/source changes are justified until real coverage output or a concrete failing test is available.

## Validation status

- Tests: not run in this increment.
- Coverage: unavailable.
- CI: blocked before job allocation; not passed.
