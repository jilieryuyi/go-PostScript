# Increment 1409 — Repair hash-name semantic CI regressions

Date: 2026-12-20
Branch: `main`

## Findings from CI run 50603764319
- The PostScript lexer change correctly treats `#` as ordinary name data, but older Lexer/Parser tests still expected PDF-style `#xx` decoding or malformed-escape errors.
- Lexer tests also expected malformed radix-looking words to lose their literal `#` character; under PostScript name semantics they must remain intact as executable names.
- `TestParseBinaryObjectSequencePreservesNameExecutionAttributes` declared eight top-level roots while its fixture contains six records. The parser correctly rejected this malformed fixture.
- gofmt check failed on `lexer/lexer_test.go`.
- Race test output repeated the same semantic test failures; no `WARNING: DATA RACE` was reported. Do not classify that run as evidence of a concurrency defect.

## Planned work
- [x] 1409.1 Audit CI logs and identify the exact failing Lexer/Parser tests, formatting failure, and malformed BOS fixture.
- [x] 1409.2 Update Lexer expectations: malformed hash suffixes remain ordinary name bytes; invalid radix lookalikes retain their full source spelling.
- [x] 1409.3 Replace obsolete Parser PDF-name-escape tests with PostScript raw-hash semantics tests covering nested structures, UTF-8 names, byte spans, delimiter lookalikes, malformed-looking suffixes, and fuzz seeds.
- [x] 1409.4 Update remaining Parser expectations for literal `#` bytes and rename misleading decoded-name test terminology.
- [x] 1409.5 Correct the BOS test fixture root count to match its six records.
- [x] 1409.6 Apply gofmt-compatible formatting to `lexer/lexer_test.go`; keep tests in existing module files.
- [ ] 1409.7 Validate latest source SHA `3f9f04d4696e1c2ea2d2a4f801133fd975627cdb` through GitHub Actions, inspect all job steps/logs, and fix any remaining failures. Run `50605572755` is queued.
- [ ] 1409.8 Mark CI validation complete only after successful executed test/format/race steps; update status and log.

## Constraints
- `main` only.
- Keep Lexer tests in `lexer/lexer_test.go` and Parser tests in `parser/parser_test.go`.
- No production-code change is planned: CI exposed stale tests and a malformed fixture, not a lexer/parser implementation regression.
- No local Go test run has been performed in this environment. CI results are the validation source.
