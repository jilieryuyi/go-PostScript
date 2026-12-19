# Increment 725 — deep Dictionary nesting and recovery

Date: 2026-12-19
Branch: main
Status: Implemented and archived; execution validation pending

## Work
- [x] Exercise a deeply interleaved Dictionary → Array → Procedure → Dictionary hierarchy and a second nested Dictionary/Array branch.
- [x] Assert operand ordering and AST node kinds, then parse a following top-level object.
- [x] Inject a mismatched closer deep in the hierarchy with CRLF/LF mixed line endings; assert exact source position.
- [x] Assert failed parsing rolls back to the non-zero outer Dictionary cursor and restores depth.
- [x] Demonstrate caller-directed skipping followed by successful parsing of an independent top-level object.
- [x] Keep tests in parser/parser_test.go and update incremental archives.
- [ ] gofmt, focused test, package/full tests, race, and vet not executed; no pass claimed.

## Constraints
No production code changes. Dictionary remains a structural container; key/value semantic validation remains outside Parser.
