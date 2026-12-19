# Increment 1076 — Remove duplicate Parser nil-receiver test

Date: 2026-12-20
Branch: `main`

## Goal
Correct a duplicate test declaration introduced by increment 1074. Preserve the original pre-existing regression test and keep the new SyntaxError nil-receiver test.

## Findings
- Current main head before this increment: `795727c385d42b58685d97b194819b03f95a9d71`.
- Inspection found two declarations named `TestResolverPanicErrorNilReceiver` in `parser/parser_test.go`.
- The original test already existed earlier in the file; the appended second declaration is redundant and would cause a Go redeclaration compile error.
- `TestSyntaxErrorNilReceiver` occurs once and is retained.
- Go CI #3174 remains pending with no jobs; Runner Diagnostic #2788 is queued. No test result is available.

## Tasks
- [x] Inspect duplicate declarations and verify the original test existed before increment 1074.
- [x] Archive this cleanup plan before editing source.
- [x] Remove only the duplicate appended `TestResolverPanicErrorNilReceiver` declaration.
- [x] Keep `TestSyntaxErrorNilReceiver` in the same Parser test file.
- [x] Correct increment 1074 plan/status/log to identify the duplicate as an accidental redundant addition and mark cleanup complete.
- [x] Recheck Actions: Go CI test job and diagnostic job are queued; neither has executed or produced logs.
- [x] Verify exactly one declaration of each nil-receiver test remains; continue coverage work in the next increment.

## Acceptance criteria
- Exactly one `TestResolverPanicErrorNilReceiver` declaration remains.
- Exactly one `TestSyntaxErrorNilReceiver` declaration remains.
- No new test file is added.
- No passing test claim without actual test output.


## Post-cleanup verification
- `parser/parser_test.go` contains exactly one `TestResolverPanicErrorNilReceiver` and one `TestSyntaxErrorNilReceiver` declaration.
- Go CI run 3175 (`50524840049`) has its `test` job queued; Runner Diagnostic run 2789 (`50524839986`) has its validation job queued. Neither has logs yet.
- Go CI: https://github.com/jilieryuyi/go-PostScript/actions/runs/50524840049
- Runner Diagnostic: https://github.com/jilieryuyi/go-PostScript/actions/runs/50524839986
