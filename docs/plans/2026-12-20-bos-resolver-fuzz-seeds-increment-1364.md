# Increment 1364 — Seed unresolved BOS system-name resolver parity cases

Date: 2026-12-20
Branch: `main`
Related parser fix: `3b8ccb63c029b6a024ffbaa610083cd88aa24acd`
CI under observation: #50589732929 / job #156100812311 (queued)

## Rationale
Increment 1363 corrected resolver-parity assertions for unresolved Type-3 and Type-6 BOS names. The fuzz harness has a Type-3 unresolved seed with executable=true, but does not explicitly seed the complementary literal Type-3 case or an unresolved Type-6 case. These branches should be deterministic corpus inputs, not dependent on mutation discovery.

## Plan

| Item | Work | Status |
|---|---|---|
| 1364.1 | Audit existing resolver fuzz corpus and unresolved-name assertions | [x] Complete |
| 1364.2 | Add Type-3 unresolved literal-name seed (executable=false) | [x] Complete |
| 1364.3 | Add Type-6 unresolved immediately-evaluated-name seed | [x] Complete |
| 1364.4 | Keep changes in existing parser/parser_test.go; commit on main | [x] Complete — 143f80d |
| 1364.5 | Recheck CI and confirm parser normal/race/fuzz results | [ ] Pending |

## Guardrails
- Work only on `main`.
- Keep all Parser tests and fuzz corpus in `parser/parser_test.go`.
- No new test file.
- Do not claim tests pass until CI or an actual test runner confirms them.
- A queued CI run is unverified and does not block continuing development.


## Progress update
- [x] Added an explicit unresolved Type-3 executable seed (index 10).
- [x] Added an explicit unresolved Type-3 literal seed (index 10).
- [x] Added an explicit unresolved Type-6 immediately-evaluated seed (index 10).
- [x] Kept all fuzz corpus entries in the existing `parser/parser_test.go`.
- [x] Commit: `143f80d134b5306148bf3a352c54db5d49025458`.
- [x] New CI #50590497335 detected for the latest source commit; test job is queued.
- [ ] Inspect full CI including Parser normal/Race and Fuzz results.
