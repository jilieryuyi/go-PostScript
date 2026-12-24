# Increment 3507 — Parser corpus manifest provenance and path-integrity validation

## Goal
Make the reproducible PostScript corpus manifest enforce its provenance, rights, parser-test linkage, expected assertions, and fixture path boundaries.

## Changes
- Extend the existing `TestPostScriptCorpusManifestMatchesFixtureBytesAndGitBlobIDs` schema to read source, rights, parser test references, and expected assertions.
- Reject entries missing provenance/rights or parser-test/assertion metadata.
- Require parser test references to use the parser test namespace.
- Restrict document fixture paths to `testdata/postscript/`, reject traversal/backslash paths, and reject duplicate paths.
- Preserve existing byte-length, Git blob SHA-1, inline reference-vector, and category-count checks.
- Keep all coverage in `parser/parser_test.go`; no new test file.

## Validation
- Static review confirms checks are additive and preserve the existing manifest inventory.
- Full Go test validation is pending user feedback; no local test command was run for this increment.
- This validates manifest integrity, not the semantic correctness of every prose assertion or corpus completeness.

## Commit
- Code: `fe4f17c2be9b23913023c5e4e3db6c28a383beda`

## Status
IMPLEMENTED / STATIC REVIEW PASSED / VALIDATION PENDING.
