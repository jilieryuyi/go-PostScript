# Increment 1211 — CI #3301 compile and formatting remediation

- Branch: `main`
- Status: Initial remediation committed; CI #3304 pending
- Goal: remove deterministic parser test compile errors and formatting blockers discovered in the first fully executed CI run, then use a fresh run to expose the remaining independent test failures.

## Work plan
- [x] Retrieve and inspect the complete CI #3301 job log and coverage artifact.
- [x] Confirm Lexer statement coverage reached 100.0% in the available profile.
- [x] Confirm Parser coverage profile is header-only because Parser test compilation failed; report 0.0% as a blocked measurement, not actual source coverage.
- [x] Identify five illegal slice comparisons in `parser/parser_test.go`.
- [x] Replace slice equality expressions with cycle-safe `reflect.DeepEqual` checks; retain identity/cycle intent and existing single Parser test file.
- [x] Normalize formatting in the existing Lexer, Parser, and VM consolidated test files.
- [x] Commit each module's changes directly to `main`.
- [ ] Inspect fresh Go CI #3304 formatting, build, full test, coverage, race, fuzz, and vet outcomes.
- [ ] Repair remaining failures based on current logs; do not weaken tests or coverage gates.
- [ ] Re-run CI after fixes and record verified results.

## CI #3301 findings
- Run: `50551556109`, source SHA `8a9175c6f479dbc7e942141ac57b1963eddcae8e`, conclusion Failure.
- Formatting gate failed for `parser/parser_test.go`, `vm/vm_test.go`, and `lexer/lexer_test.go`.
- Full `go test ./...` was skipped by workflow dependency after formatting failure.
- Lexer coverage: 100.0%.
- Parser coverage: 0.0% profile (only `mode: set`) because invalid slice comparisons prevented package test compilation.
- Race job ran but exposed multiple failing Lexer/VM tests and the Parser compile errors.
- Parser compile errors: `nestedPayload[1] != nestedPayload`, `siblingSnapshot[0] != nestedPayload`, `secondPathSnapshot[0] != nestedPayload`, `peerPayload[0] != nestedPayload`, and `objectBacking[1].Value != viewB`.
- Lexer Fuzz passed. Parser fuzz and vet were blocked by the same Parser test compilation errors.

## Changes delivered
- `parser/parser_test.go`: five slice comparisons now use `reflect.DeepEqual`, which supports cyclic slice graphs and avoids illegal Go slice comparisons.
- `parser/parser_test.go`, `vm/vm_test.go`, `lexer/lexer_test.go`: formatting normalized and extra blank lines removed without creating additional test files.

## Validation status
- [x] Deterministic Parser test compile errors addressed in source.
- [x] Formatting normalization committed.
- [ ] Fresh CI #3304 pending; no claim that the remediation has passed until the run completes.
- [ ] Remaining runtime failures from #3301 require classification against the fresh full test run.
