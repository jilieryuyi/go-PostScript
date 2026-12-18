# Development Status

> Branch: `main`  
> Updated: 2026-12-19

## Overall
The repository has an established front-end, object model, VM foundation, and a growing set of core operators. The project remains an early implementation and does not claim PostScript LanguageLevel 3 conformance.

## Current focus
**Dictionary numeric-key semantics**, particularly floating-point keys and integer/real equivalence.

## Source inspection
- [x] Dictionary supports insertion-ordered scalar-key storage.
- [x] Integer keys compare with real keys when the real is an exact representable integer equal to the int64 value.
- [x] Integer/real comparison avoids lossy conversion of large int64 values to float64.
- [x] NaN dictionary keys are rejected.
- [x] IEEE-754 positive and negative zero compare as equal under Go float equality.
- [x] Dictionary copy normalizes aliases and validates capacity before mutating the destination.

## This batch
- [x] Added `object/dictionary_test.go` with grouped table-driven tests for floating-point keys, signed zero, exact integer/real aliases, precision boundaries, infinities, and NaN rejection across Put/Get/Delete.
- [x] Added `DEVELOPMENT_PLAN.md` and this status file.
- [ ] Go tests have not yet been executed in this environment; do not interpret test source addition as a passing test run.
- [ ] Dictionary behavior test coverage has been expanded, but the module is not marked complete until tests execute and integration coverage is reviewed.

## CI
- Earlier push workflow `Runner Diagnostic`, run #1804 was queued when checked. No workflow run was returned for the latest test commit; current CI outcome is unknown.
- CI failures are tracked separately and do not block independent implementation work.

## Quality gates
- Tests must be colocated with the package/module they cover.
- Group related cases in table-driven tests; avoid unnecessary test-file proliferation.
- Record local test outcomes and CI outcomes separately.
- A failing CI workflow is tracked but does not suspend independent development.

## Roadmap
See [DEVELOPMENT_PLAN.md](DEVELOPMENT_PLAN.md) for the incremental roadmap and batch log.
