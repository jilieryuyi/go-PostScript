# Increment 2103 — reconcile lexer/object and repair VM test API mismatches

## Scope
Address the newly reported build errors using the current `main` source as the authority.

## Changes
- [x] Replace invalid `ExecutionStack.Peek` test calls with direct inspection of the package-private backing value after confirming stack length.
- [x] Adapt the dictionary assertion to the current three-result `Dictionary.Get` API.
- [x] Declare the local operand snapshot before its first use in the unterminated-EOF token test.
- [x] Add a `Len` helper to the local chunked-reader test fixture.
- [x] Replace VM tests' illegal access to `object.File` private EOF fields with public `File.Read` behavior checks.
- [x] Scan VM tests: no references remain to the reported unsupported APIs/private fields.
- [x] Verify current lexer source around line 559 is syntactically valid and current object tests already contain the prior File.Write/typed-nil fixes.
- [ ] Execute `go test ./... -count=1 -v -timeout 10s`; local checkout is unavailable because GitHub DNS resolution fails in this environment.

## Status
Reported VM source mismatches repaired in current main. The lexer/object diagnostics point to stale source content. Runtime verification remains pending; hosted CI is intentionally ignored.
