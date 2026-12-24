# Increment 3584 — BOS shared Name string-reference semantics

## Goal

Verify the PLRM Third Edition §3.14.2 rule that multiple Name objects may reference the same string value and that this is encouraged because names are unique by definition.

## Scope and findings

- A BOS Type-3 Name record carries a positive length and character-data offset.
- Two literal Name records now reference the exact same non-empty range (offset 16, length 4, bytes `name`) in one normal-header BOS token.
- The regression continues through Lexer, Parser, `object.Convert`, and VM execution. The following ASCII `eq` must return true.
- This is Name value uniqueness/equality, not mutable PostScript String aliasing. Name spelling is immutable; this fixture does not justify introducing a Type-5 String aliasing cache.
- This is distinct from the VM local/global allocation-mode requirement recorded in Increment 3581.

## Changes

- Added `TestInterpreterPreservesSharedBOSNameStringReference` to the existing `vm/vm_test.go`.
- Updated `docs/POSTSCRIPT_PARSING_100_PERCENT_ROADMAP.md`, `docs/SYNTAX_SUPPORT.md`, `docs/POSTSCRIPT_PARSING_REQUIREMENTS.md`, and `docs/DEVELOPMENT_STATUS.md`.
- No production-code changes; no new test file.

## Validation

- **IMPLEMENTED / VALIDATION PENDING (90%).**
- Await user-reported local `go test ./... -count=1 -v -timeout 300s` result. Do not rerun solely to duplicate the user's validation.
- Ignore all CI results.

## Overall parsing-100% status

This increment does not close any of the existing global gates: native external BOS-bearing PS/EPS corpus evidence (BOS-10/CORPUS-03), execution of the six sustained fuzz campaigns (ROBUST-01), or final clause-by-clause PLRM conformance closure across the 66 stable requirement IDs. Do not claim overall LanguageLevel 3 parsing conformance at 100%.

## Next

After local validation is reported, continue the finite PLRM gap audit. Prioritize true lexical/grammar/parser omissions; keep runtime-only semantic gaps separately tracked and do not inflate the syntax coverage denominator.
