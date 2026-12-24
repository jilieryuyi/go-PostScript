# Increment 3564 — PLRM §3.14.2 BOS semantic-boundary audit

Date: 2026-12-24
Repository: jilieryuyi/go-PostScript
Target branch: main

## Objective

Audit the division of responsibility among Lexer, Parser, object conversion, and VM execution for the PLRM §3.14.2 Binary Object Sequence semantics. Preserve the distinction between parsing an executable array object and the execution behavior selected by its consumption context.

## Normative points to reconcile

1. A BOS is scanned as one self-contained token and materializes an executable array.
2. When encountered directly in a file being executed, the interpreter performs the BOS immediate-execution behavior.
3. A BOS nested in an ASCII procedure body is deferred with the procedure until that procedure is invoked.
4. When consumed by the `token` operator, the BOS is returned as data with the token-success flag; it is not implicitly executed by the token operator.
5. Object type and literal/executable attributes remain attached to their respective records; BOS top-level tag belongs to the sequence/top-level object, while subsidiary record tag bytes remain zero.
6. System-name substitution occurs during scanning/resolution and must preserve the PLRM distinction between ordinary names and immediately evaluated names.

## Existing coverage found during static audit

- `parser/parser_test.go`: `TestParseBinaryObjectSequencePreservesExecutableAttributes`, `TestParseBOSArrayExecutableAttributesRemainLocal`, `TestParseSourceBOSDefinedTypesPreserveExecutableAttributeSemantics`, `TestParseBOSResolverMissPreservesEncodedNameSemantics`, and `TestParseBOSResolvedEncodedNamePreservesLiteralFlag`.
- `vm/vm_test.go`: `TestInterpreterExecutesBOSAtTopLevelAndDefersInsideProcedure` covers direct top-level execution and deferral until procedure invocation.
- `vm/vm_test.go`: `TestTokenFileOperatorBinaryObjectSequenceBoundaries` and `TestTokenFileOperatorBOSByteOrdersAndExtendedHeader` cover BOS consumed as token data, token success, object values, and stream continuation.
- `lexer/lexer_test.go`: exhaustive object-type, executable-attribute, header, tag, name/system-name, array-reference, payload-boundary, and malformed-input tests.

## Work plan

- [ ] Complete a requirement-by-requirement assertion audit of the listed tests against PLRM §3.14.2 and related §3.14.3 semantics.
- [ ] Check that tag association is tested as sequence-level metadata and that subsidiary tag bytes are rejected for all relevant record classes.
- [ ] Check whether direct-file vs procedure vs `token` distinctions are tested for both representative valid values and non-executable side effects.
- [ ] Add a test only if the audit identifies a concrete missing assertion; append to the existing module test file.
- [ ] Update `docs/POSTSCRIPT_PARSING_REQUIREMENTS.md` with the final evidence and responsibility boundary.

## Non-goals / evidence gates

- This audit does not close CORPUS-03/BOS-10; a native external BOS-bearing PS/EPS document with verifiable provenance and redistribution license is still missing.
- Do not claim overall LanguageLevel 3 parsing conformance is 100% based on Go tests alone.
- Do not treat parser AST construction as execution; immediate execution is a VM/interpreter behavior selected by the consumption context.

## Validation

- Latest user-reported `go test ./... -count=1 -v -timeout 300s` passed. Do not rerun unless a new code/test change is made and user asks for validation.
- Ignore CI results.

## Status

IN PROGRESS — static inventory completed; detailed assertion audit remains.
