# Increment 1194 — Parser Parse result and error memoization contract

- Branch: `main`
- Status: Test implementation complete; runtime validation pending
- Goal: lock down the public Parser.Parse single-flight cache contract for sequential callers: successful AST identity and failed parse error identity remain stable across repeated calls.
- [x] Review Parser.Parse implementation and existing concurrent single-flight tests.
- [x] Confirm concurrent Parse is covered; identify the missing focused sequential success/failure cache assertions.
- [x] Archive this incremental plan before changing tests.
- [x] Add one consolidated regression test in `parser/parser_test.go` covering repeated successful Parse and repeated failed Parse.
- [x] Assert successful calls return the same non-nil Program pointer and do not append/consume AST nodes again.
- [x] Assert failed calls return nil Program and the same cached SyntaxError instance, preserving its message and position.
- [x] Keep parser tests in the existing module test file; no new test file.
- [x] Review test setup and diff; the test uses lexer-produced EOF framing and checks parser position stability on both paths.
- [ ] Run gofmt, focused parser tests, and full Parser/Lexer coverage workflow if a runnable checkout is available; otherwise report execution as unverified.
- [x] Inspect CI for code commit `94c3ac935d65a85be86b5f66ad2229230d21f9f6`: Go CI Run `50550066755` (#3299) is Pending with zero jobs and no logs/test output.

## Scope

Test-only contract clarification for the parser's sync.Once result cache. No parser production behavior changes.

## Completion criteria

Both successful and failed sequential Parse calls prove stable cached results. All tests remain grouped in `parser/parser_test.go`.

## Delivery status

- [x] Sequential Parse cache regression committed in `parser/parser_test.go`.
- [ ] Local formatting and tests pending; no pass is claimed.
- [x] CI inspected: Go CI Run `50550066755` (#3299) is Pending with zero jobs and no logs; runtime validation remains pending.
