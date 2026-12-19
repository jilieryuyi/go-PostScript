# Increment 1194 — Parser Parse result and error memoization contract

- Branch: `main`
- Status: In progress
- Goal: lock down the public Parser.Parse single-flight cache contract for sequential callers: successful AST identity and failed parse error identity remain stable across repeated calls.
- [x] Review Parser.Parse implementation and existing concurrent single-flight tests.
- [x] Confirm concurrent Parse is covered; identify the missing focused sequential success/failure cache assertions.
- [x] Archive this incremental plan before changing tests.
- [ ] Add one consolidated regression test in `parser/parser_test.go` covering repeated successful Parse and repeated failed Parse.
- [ ] Assert successful calls return the same non-nil Program pointer and do not append/consume AST nodes again.
- [ ] Assert failed calls return nil Program and the same cached SyntaxError instance, preserving its message and position.
- [ ] Keep parser tests in the existing module test file; no new test file.
- [ ] Review test setup and diff.
- [ ] Run gofmt, focused parser tests, and full Parser/Lexer coverage workflow if a runnable checkout is available; otherwise report execution as unverified.
- [ ] Inspect CI run/jobs/logs and update the plan, status, and log.

## Scope

Test-only contract clarification for the parser's sync.Once result cache. No parser production behavior changes.

## Completion criteria

Both successful and failed sequential Parse calls prove stable cached results. All tests remain grouped in `parser/parser_test.go`.

## Delivery status

- [ ] Test coverage pending.
- [ ] Local formatting and tests pending; no pass is claimed.
- [ ] CI validation pending.
