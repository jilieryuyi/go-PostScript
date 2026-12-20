# Increment 1375 — Syntax matrix validation-status reconciliation

Date: 2026-12-20
Branch: `main`
Current validation: CI #3529 / run `50592359068`, source `a58e0b30a997a4e2daa848c41d0e377149de91b2`

## CI checkpoint

- #3529 remains queued; job `156108860869` has no execution steps yet.
- The immediately preceding #3528 completed with failure on a single deterministic Parser test-helper assertion across four seeds and the same Race test. The failure was traced to a skipped intermediate Z node in the W-rooted expected graph.
- In #3528, Lexer and Parser statement coverage gates both passed at 100.0%; lexer fuzz, parser-source fuzz, arbitrary-token fuzz, and vet passed. Full tests and Race failed due to that test assertion.
- The correction is committed to `parser/parser_test.go` as `a58e0b30`; #3529 is the validation run for that fix.

## Documentation reconciliation

Reviewed `docs/SYNTAX_SUPPORT.md` against current implementation history and CI evidence. Several early paragraphs remain historical but read as current status (e.g. “coverage not measured”, “tests not run”). Rather than rewriting historical development notes, add a dated status snapshot that clearly supersedes those initial-baseline statements.

Important distinction retained:
- 100.0% Go statement coverage for Lexer and Parser has passed the #3528 CI coverage gates.
- The entire CI is not green because the same incorrect test assertion failed ordinary and Race runs.
- PostScript language grammar/encoding conformance is a separate standard-by-standard checklist and is not proven by Go statement coverage.
- #3529 must pass the complete suite before current code can be marked tested; full PLRM production-by-production audit and real mixed-encoding sample validation remain open.

## Incremental plan

| Item | Work | Status |
|---|---|---|
| 1375.1 | Recheck #3529 and current main/source revisions | [x] Complete |
| 1375.2 | Compare syntax matrix's baseline claims with recent CI evidence | [x] Complete |
| 1375.3 | Add a dated validation snapshot without erasing historical notes | [ ] In progress |
| 1375.4 | Update cumulative plan/status/log | [ ] Pending |
| 1375.5 | Inspect #3529 and fix any reproducible remaining failure | [ ] Blocked |
| 1375.6 | Complete PLRM grammar/encoding audit and real sample regression | [ ] Pending |

## Guardrails

- Documentation-only update while #3529 is queued; do not push another source commit.
- Keep syntax conformance distinct from Go statement coverage.
- Keep tests grouped in `lexer/lexer_test.go` and `parser/parser_test.go`.
- No claim of full validation until #3529 completes successfully.
