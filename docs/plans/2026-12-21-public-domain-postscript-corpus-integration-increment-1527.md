# Increment 1527 — Public-domain PostScript corpus integration

## Objective

Add one real-world PostScript source fixture to complement the original synthetic EPS smoke tests. Use `doretree.ps`, a 137 KB / 2,486-line Ghostscript example whose source explicitly dedicates the work to the public domain; Ghostscript's own example-file documentation also identifies it as public domain.

## Provenance and rights

- Source: `https://raw.githubusercontent.com/kangear/ghostscript/master/examples/doretree.ps`.
- The file itself contains the author's explicit public-domain dedication dated 23 February 2000.
- Ghostscript documentation lists `doretree.ps` as public domain: `https://sources.debian.org/data/main/g/ghostscript/9.27~dfsg-2%2Bdeb10u5/doc/Psfiles.htm`.
- Preserve the source fixture byte-for-byte and add a nearby README documenting source URL, author dedication, date, and the documentation corroboration.
- Do not import other Ghostscript examples without separately checking their individual rights; Ghostscript's source distribution is otherwise AGPL/GPL-licensed.

## Scope

- Add the original fixture at `testdata/postscript/doretree.ps` and provenance at `testdata/postscript/README.md`.
- Add one public `ParseSource` regression to the existing `parser/parser_test.go`; no new test file.
- Assert successful parsing, a substantial non-empty AST, opening literal/executable name attributes, procedure construction, and trailing source objects.
- Assert representative source token spans remain within the fixture byte slice and reproduce their exact source spelling.
- This fixture is ASCII PostScript; it does not close the separate real-world mixed ASCII/binary corpus gap.

## Acceptance checklist

- [x] Archive plan before fixture/test implementation.
- [x] Added the 137,290-byte public-domain fixture at `testdata/postscript/doretree.ps` without changing its source contents.
- [x] Added `testdata/postscript/README.md` with source URL, author/date dedication, and independent Ghostscript documentation reference.
- [x] Added `TestParseSourcePublicDomainDoreTreeCorpus` to `parser/parser_test.go`; it checks successful AST construction, literal/executable names, procedure structure, final object, and exact token source slices.
- [x] Kept all Parser tests in `parser/parser_test.go`; no new test file.
- [ ] Hosted CI #3825 must pass gofmt, full tests, 100% Lexer/Parser statement coverage, Race, all three Fuzz targets, Vet, and coverage/diagnostics uploads on source SHA `ad214dc1380677ecbf1715a0ae7b178eadab6ad0`.
- [x] CI #3825 completed successfully on exact final source SHA `ad214dc1380677ecbf1715a0ae7b178eadab6ad0`.

## Dependencies and constraints

- Increment 1526 audits Parser structure and the syntax/runtime-semantics boundary.
- Current latest successful source validation: CI #3823 / run 50681466241 on source SHA `fb0a2abab9668e582a837afb1d67ada60374aed1`; all 17 steps passed.
- Continue on `main`; keep Parser tests in `parser/parser_test.go`; no production behavior changes are planned unless the real corpus exposes a specification-backed parser defect.


## Final acceptance — CI #3825
- [x] Exact source SHA: `ad214dc1380677ecbf1715a0ae7b178eadab6ad0`.
- [x] CI run `50681869574` / #3825 completed `success`; all 17 configured steps succeeded.
- [x] gofmt, full `go test ./...`, Lexer/Parser 100.0% statement-coverage gates, coverage uploads, Race, Lexer Grammar Fuzz, Parser Source Fuzz, Parser Arbitrary Token Streams Fuzz, Vet, and diagnostics upload all passed.
- [x] The public-domain Dore Tree corpus parses successfully through public `ParseSource`; no production-code change or new test file was needed.
- [x] Increment 1527 is COMPLETED.
