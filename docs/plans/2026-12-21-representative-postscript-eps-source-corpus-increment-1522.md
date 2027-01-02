# Increment 1522 — Representative PostScript/EPS source corpus smoke test

## Objective

Add one compact, original, representative PostScript/EPS source program to the public `ParseSource` integration suite. The goal is to validate the front end against a realistic combination of Document Structuring Conventions (DSC) comments and common PostScript source constructs, rather than adding another narrow token-only matrix.

This is a parser integration smoke test, not a claim of complete PLRM or DSC conformance and not a substitute for validation against a licensed real-world PS/EPS corpus.

## Scope

- Use an original, small inline source sample; do not copy a copyrighted third-party document.
- Include an EPS header and DSC metadata comments, executable and literal names, procedure definitions, nested arrays and dictionaries, integer/real operands, escaped literal strings, and representative graphics/text operators.
- Parse only through the public `ParseSource` API.
- Assert AST root structure and selected nested token kinds/values/executable attributes.
- Assert selected token source slices and byte-offset/line/column positions, including CRLF handling.
- Reuse the existing `parser/parser_test.go`; do not create a separate Parser test file.
- Add the sample as a seed to the existing public ParseSource parity fuzz target only if the current seed organization supports it without introducing duplication.

## Acceptance checklist

- [x] Archive this plan before source implementation.
- [x] Confirmed the sample is a valid structural PostScript/EPS source: DSC records are comments and the executable source contains procedure/dictionary definitions and graphics operators.
- [x] Add the representative source integration regression in the existing Parser test file.
- [x] Asserted eight AST roots, procedure/dictionary structure, escaped string decoding, numeric values, literal/executable attributes, exact source slices, and CRLF-aware positions.
- [x] Keep all Parser tests grouped in `parser/parser_test.go`; no new test file.
- [x] CI #3821 / run 50680784590 passed every configured gate on exact source SHA `7a0ab559d86a38fbd8cdfe2a41c2bbc27133611d`.

## Dependencies and workflow

- Increment 1521 is accepted after CI #3818 passed all gates on source SHA `0533c69383ff72ebd4f0a3dbca29e6904ba62789`.
- Keep each increment's plan and completion status in `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `DEVELOPMENT_LOG.md`.
- CI #3819 on the initial source commit failed gofmt and the Parser test exposed an incorrect expected end column (actual exclusive column 8). The extra blank line was removed in `a3f9255affc284ba8ae0ec06f129f83cf6a397a4`; the end-column assertion was corrected in `7a0ab559d86a38fbd8cdfe2a41c2bbc27133611d`. CI #3820 validates the prior SHA and is expected to reproduce the assertion failure; CI #3821 must pass on the corrected SHA before acceptance.
- If the audit shows that the sample duplicates existing coverage without adding useful integration evidence, record that finding and close the increment without a speculative test.


### Increment 1522 — CI remediation
- [x] CI #3819 identified the exact CRLF position expectation defect: `DrawBox` spans columns 1–8 (exclusive end), not 1–7.
- [x] Corrected the expected exclusive end column to 8 in source commit `7a0ab559d86a38fbd8cdfe2a41c2bbc27133611d`.
- [x] CI #3821 passed all gates on the corrected source SHA; CI #3820 targeted the preceding SHA and was not used for acceptance.

### Implementation and CI #3819 diagnosis
- [x] Added an original EPS source regression through public ParseSource in parser/parser_test.go.
- [x] Added the same sample to FuzzParseSourcePublicAPIParity as a seed.
- [x] Hosted Parser test confirms the DSC header/comments are skipped and the source parses into the expected eight roots with nested procedure/dictionary/array, escaped string, integer/real values, and graphics operators.
- [x] CI #3819 logs isolate the only test assertion failure: final DrawBox token ends at column 8 (exclusive end), while the test expected column 7.
- [x] CI #3819 was cancelled when a later main commit arrived; gofmt also reported one redundant blank line before the test comment.
- [x] Corrected the exclusive end-column expectation and removed the redundant blank line; replacement CI #3821 passed.
- Status: IMPLEMENTED — ACCEPTANCE PENDING.


### CI remediation update
- [x] Corrected the final `DrawBox` token's exclusive end column from 7 to 8 in source commit `7a0ab559d86a38fbd8cdfe2a41c2bbc27133611d`.
- [x] CI #3821 passed every gate on the corrected source SHA before acceptance.


### CI #3820 / #3821 reconciliation
- [x] CI #3820 confirmed gofmt passed; its standard test and Race steps failed only on the final invocation's exclusive end-column assertion (expected column 7, actual column 8); zero data-race warnings.
- [x] CI #3820 was cancelled after the follow-up source commit arrived; it is not an acceptance run.
- [x] Corrected the exclusive end-column expectation to 8 in source commit 7a0ab559d86a38fbd8cdfe2a41c2bbc27133611d.
- [x] CI #3821 checks out that corrected source SHA and gofmt has passed; full tests are running.
- [x] Complete CI #3821 accepted Increment 1522.


### CI #3821 progress
- [x] CI #3821 checks out source SHA 7a0ab559d86a38fbd8cdfe2a41c2bbc27133611d.
- [x] gofmt passed.
- [x] Full `go test ./...` passed, including the representative EPS regression.
- [x] Lexer and Parser statement coverage gates passed at 100.0% each; coverage reports uploaded.
- [x] Race, all three Fuzz targets, Vet, and diagnostics upload passed.


### CI #3821 additional gates
- [x] Race detector passed.
- [x] Lexer grammar Fuzz, Parser source Fuzz, Parser arbitrary-token-stream Fuzz, Vet, and diagnostics upload passed.


### CI #3821 additional gates
- [x] Lexer grammar Fuzz passed.
- [x] Parser source grammar Fuzz passed.
- [x] Parser arbitrary-token-stream Fuzz passed.
- [x] Vet and diagnostics upload passed.


### Final implementation refinement
- [x] Extracted the EPS bytes into one shared `representativeEPSProgramSource()` helper used by both the deterministic ParseSource regression and the public parity Fuzz seed, avoiding duplicate sample literals.
- [x] Kept all changes in parser/parser_test.go; no new test file and no production code changes.
- Source commit: 51fb5f278455963b2683252545a90bea018d68de.
- [ ] Hosted CI must pass on the exact source SHA before completion.
- Status: IMPLEMENTED — ACCEPTANCE PENDING CI.


## Final acceptance — CI #3821
- [x] Exact source SHA: `7a0ab559d86a38fbd8cdfe2a41c2bbc27133611d`.
- [x] CI run `50680784590` / #3821: job completed with `success`; all 17 configured steps succeeded.
- [x] gofmt, `go test ./...`, Lexer/Parser 100.0% statement coverage gates, coverage artifacts, `go test -race ./...`, Lexer Grammar Fuzz, Parser Source Fuzz, Parser Arbitrary Token Streams Fuzz, `go vet ./...`, and diagnostics artifacts all passed.
- [x] Increment 1522 is COMPLETED. The test and fuzz seed remain in `parser/parser_test.go`; no production code or new test file was added.


### CI #3822 diagnosis and remediation
- [x] CI #3822 identified two test-only issues: one redundant blank line before the shared helper and double-escaped CRLF sequences in the helper's Go string literals.
- [x] The latter caused the helper to return literal backslash-r/backslash-n bytes, so the EPS header comment consumed the entire sample and the parser returned zero roots.
- [x] Corrected the helper to use actual Go CRLF escapes and removed the redundant blank line in source commit fb0a2abab9668e582a837afb1d67ada60374aed1.
- [x] No production code changes; test and fuzz seed now share the same correctly encoded sample.
- [ ] Replacement CI must pass all gates on the corrected source SHA.


### CI #3823 progress
- [x] CI #3823 checks out corrected source SHA fb0a2abab9668e582a837afb1d67ada60374aed1.
- [x] gofmt passed.
- [x] Full `go test ./...` passed, including EPS ParseSource regression and shared parity Fuzz seed.
- [x] Lexer and Parser statement coverage gates passed at 100.0% each; coverage reports uploaded.
- [ ] Race, three Fuzz targets, Vet, and diagnostics remain running/pending.


### CI #3823 additional gates
- [x] Race detector passed.
- [x] Lexer grammar Fuzz passed.
- [ ] Parser source Fuzz, Parser arbitrary-token-stream Fuzz, Vet, and diagnostics remain pending.


### Final acceptance — CI #3823
- [x] CI #3823 / run 50681466241 completed SUCCESS on exact source SHA fb0a2abab9668e582a837afb1d67ada60374aed1.
- [x] gofmt passed.
- [x] Full `go test ./...` passed, including the representative EPS regression.
- [x] Lexer and Parser statement coverage enforcement passed at 100.0% each.
- [x] Race detector passed.
- [x] Lexer grammar Fuzz passed.
- [x] Parser source grammar Fuzz passed.
- [x] Parser arbitrary-token-stream Fuzz passed.
- [x] `go vet ./...` passed.
- [x] Coverage and test/race diagnostic artifacts uploaded successfully.
- Status: COMPLETED.
