# Increment 1375 — Syntax matrix validation-status reconciliation

Date: 2026-12-20
Branch: `main`
Current validation: CI #3529 / run `50592359068`, source `a58e0b30a997a4e2daa848c41d0e377149de91b2`

## CI checkpoint (reconciled 2026-12-20)

- #3529 (`a58e0b30`) did start a hosted Runner. Its test, gofmt, Lexer/Parser coverage gates (100.0%), Race, three Fuzz jobs and Vet steps all report success; the overall workflow run was later marked `cancelled`, so retain that distinction rather than calling the run fully successful.
- The #3528 deterministic Parser helper assertion failure was traced to a skipped intermediate Z node in the W-rooted expected graph and corrected in `parser/parser_test.go` as `a58e0b30`. The #3529 step results show the correction passed each executed validation step.
- Increment 1374's final source commit `a76429f` is being validated by #3539 (`50595456480`); as of this update its job is still `queued` with no Runner and no steps. This is the outstanding CI gate for the current source.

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
| 1375.3 | Add a dated validation snapshot without erasing historical notes | [x] Complete |
| 1375.4 | Update cumulative plan/status/log | [x] Complete |
| 1375.5 | Inspect #3529 and fix any reproducible remaining failure | [x] Complete — all executed steps succeeded; overall run was cancelled |
| 1375.6 | Complete PLRM grammar/encoding audit and real sample regression | [ ] Pending |

## Guardrails

- Documentation-only reconciliation while #3539 validates the latest source; do not push another source commit.
- Keep syntax conformance distinct from Go statement coverage.
- Keep tests grouped in `lexer/lexer_test.go` and `parser/parser_test.go`.
- Do not call #3529 a successful workflow run; record its successful steps and cancelled overall conclusion separately. Do not mark Increment 1374 tested until #3539 finishes successfully.
