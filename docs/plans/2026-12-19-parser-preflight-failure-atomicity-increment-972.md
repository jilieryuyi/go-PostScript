# Parser preflight failure atomicity — Increment 972

## Context
The Runner Diagnostic job for commit `058f2687d33d27fb682ea64ad03abaa927b41f56` completed its full-suite step with failures. The 100% Lexer and Parser statement coverage gate passed, but test correctness is not established. Parser failures specifically show that preflight errors mutate the parser cursor, contradicting existing tests and the parser's failure-atomicity expectation. Unknown-token diagnostics also differ from the established expected message.

## Scope
- Work directly on `main`; inspect current remote HEAD before each write.
- Keep Parser tests in `parser/parser_test.go`.
- Make token-stream preflight side-effect-free: validation errors must leave `pos` and `depth` unchanged.
- Align unknown token kind diagnostic with the existing colon-delimited contract.
- Update Increment 970 malformed-EOF cursor expectations to the same atomic contract.
- Do not change lexer behavior or weaken unrelated failing tests.
- Record full-suite failures separately from statement coverage.

## Checklist
- [x] Remove cursor advancement on token-stream preflight failure.
- [x] Return stable `unknown token kind: N` diagnostic.
- [x] Assert EOF framing and unknown-kind failures preserve cursor/depth and cached error.
- [ ] Update development status, log, and plan.
- [ ] Verify with fresh Go CI / Runner Diagnostic output; do not claim tests pass without it.

## Acceptance
Parser preflight errors are atomic and deterministic; regression tests remain in the single Parser test file. Full-suite and race status are reported accurately. CI failure does not block the next planned increment.


## Implementation record

- Commit `5a301178177469fb748f98b15b79259dfbc0c8cf`: removed cursor advancement from the token-stream preflight error path. Invalid EOF framing, missing EOF, trailing tokens, and unknown token kinds now fail before parser cursor/depth mutation.
- Commit `3c56a450f4fa6cb9044be691908f2e0fb37ff8da`: updated the Increment 970 EOF regression matrix so every preflight rejection expects cursor/depth `0/0`.
- Unknown token kind diagnostics now use `unknown token kind: N`, matching existing Parser test contract.
- No test file was added; all Parser regressions remain in `parser/parser_test.go`.

## Verification

- [ ] Fresh Go test, race, and fuzz validation pending.
- [ ] Formatting failure in Go CI #2950 remains unresolved at the exact-file level because the job-log endpoint currently returns 404. Runner Diagnostic #2564 did run the suite and exposed broad pre-existing Lexer/Object/Parser failures; its coverage reports still show 100.0% statement coverage for both Lexer and Parser. Coverage is not a substitute for passing tests.
