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
- [ ] Add the public-domain fixture without modifying its contents.
- [ ] Add fixture provenance and rights note beside it.
- [ ] Add public ParseSource corpus regression to parser/parser_test.go.
- [ ] Keep all Parser tests consolidated; no new test file.
- [ ] Run gofmt, go test ./..., 100% Lexer/Parser statement coverage, Race, all three configured Fuzz targets, go vet ./..., and upload coverage/diagnostics.
- [ ] Accept only after hosted CI passes on the exact final source SHA.

## Dependencies and constraints

- Increment 1526 audits Parser structure and the syntax/runtime-semantics boundary.
- Current latest successful source validation: CI #3823 / run 50681466241 on source SHA `fb0a2abab9668e582a837afb1d67ada60374aed1`; all 17 steps passed.
- Continue on `main`; keep Parser tests in `parser/parser_test.go`; no production behavior changes are planned unless the real corpus exposes a specification-backed parser defect.
