# Parser arbitrary-token fuzz invariant and VM Vet repair — Increment 956

## Evidence

- Go CI #2898 / Runner Diagnostic #2512 ran against Parser CRLF test commit `43bd6fb`.
- Parser fuzz target `FuzzParserArbitraryTokenStreams` fails seed #15 at `parser/parser_test.go:3071`: pre-parse token-stream validation may leave the cursor at a non-final EOF when it rejects tokens after EOF. The helper currently assumes every EOF failure location must be the final token.
- Go Vet reports an argument-order mismatch in `vm/vm_test.go` near line 7924: the format string expects operator text (`%s`) but the argument list supplies an `object.Object` first.
- Increment 955 already repaired several deterministic Parser fixture source spans and cursor expectations in `parser/parser_test.go` (commit `87b7acd`); do not duplicate those edits.
- The 43bd6fb run reported Parser 97.2% and Lexer 99.4% statement coverage. Fresh coverage for the repaired fixtures is pending Runner Diagnostic #2513.

## Scope

- Keep working directly on `main`.
- Correct the arbitrary-token fuzz helper so a non-final EOF is accepted only as the expected prevalidation failure location when the stream contains tokens after EOF; do not weaken parser validation.
- Correct the VM test diagnostic argument order so `%s` receives the operator string and `object.Object` remains formatted with `%#v`.
- Keep Parser tests in `parser/parser_test.go` and VM tests in `vm/vm_test.go`; no new test files.
- Inspect Runner Diagnostic #2513 for remaining concrete failures before choosing further parser fixture or coverage work.

## Checklist

- [x] Archive this incremental plan before implementation.
- [x] Fixed the arbitrary-token fuzz helper to accept a non-final EOF cursor only for the `tokens found after EOF` prevalidation error. Commit: `be0b305`.
- [x] Fixed the VM test diagnostic argument order so `%s` receives the operator and `%#v` formats the `object.Object`. Commit: `6354732`.
- [ ] Fresh CI for commits `be0b305` and `6354732` has not yet been observed; the earlier Runner Diagnostic #2513 was against `87b7acd`, before these two fixes.
- [ ] Update plan/status/log with commit and measured results.

## Acceptance

- `FuzzParserArbitraryTokenStreams` no longer rejects a valid prevalidation failure cursor solely because the first EOF is non-final.
- Go Vet no longer reports the known format mismatch.
- Production parser validation is unchanged.
- Tests remain grouped by module; no new test files.
- Coverage and CI status are reported from actual runs, not inferred.
