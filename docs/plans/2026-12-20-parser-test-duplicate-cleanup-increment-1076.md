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
- [ ] Correct increment 1074 plan/status/log to identify the duplicate as an accidental redundant addition and mark cleanup complete.
- [ ] Recheck Actions and report whether a runner has actually executed tests.
- [ ] Continue Parser coverage work only after ensuring the test file has no duplicate function declarations.

## Acceptance criteria
- Exactly one `TestResolverPanicErrorNilReceiver` declaration remains.
- Exactly one `TestSyntaxErrorNilReceiver` declaration remains.
- No new test file is added.
- No passing test claim without actual test output.
