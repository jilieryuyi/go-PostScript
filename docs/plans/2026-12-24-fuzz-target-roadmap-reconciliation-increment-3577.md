# Increment 3577 — fuzz target declaration and roadmap consistency audit

Date: 2026-12-24
Repository: jilieryuyi/go-PostScript
Branch: main

## Scope

Validate that the six commands in `docs/POSTSCRIPT_FUZZING_PLAN.md` refer to real Go fuzz target declarations, then reconcile current status across the fuzz plan, 100% roadmap and historical syntax-support record.

## Fuzz command declaration check

Fetched current `main` versions of `lexer/lexer_test.go` and `parser/parser_test.go` and enumerated all `Fuzz...` declarations.

All six Tier-1 target names exist exactly as written:

- `lexer.FuzzLexerArbitraryByteInputDoesNotPanic`
- `lexer.FuzzLexerBinaryTokenTruncationAndBounds`
- `lexer.FuzzDecodeBinaryObjectSequenceBounds`
- `parser.FuzzParserArbitraryTokenStreams`
- `parser.FuzzParserSharedCyclicBOSRootsAcrossTokens`
- `parser.FuzzParseSourcePublicAPIParity`

No missing target declaration or package mismatch found. Added this declaration audit to `docs/POSTSCRIPT_FUZZING_PLAN.md`.

Important: this is a static command consistency check. No fuzz mutation campaign was executed in this environment. The campaign remains pending until six actual local runs and their result records are supplied.

## Roadmap and historical status reconciliation

- Appended a current Increment 3577 state snapshot to `docs/POSTSCRIPT_PARSING_100_PERCENT_ROADMAP.md`, including the 66-row inventory, P1–P8 status, external BOS corpus gap, fuzz campaign status and final conformance gates.
- Corrected the stale Increment 3566 note in `docs/SYNTAX_SUPPORT.md`: the file-form `token` `#xx` parity change is accepted after the subsequent user-reported latest-main full-suite pass. Explicitly states that test acceptance is not itself final PLRM conformance.
- No requirement rows were promoted to `conformant`; no percentage or 100% claim was made.

## Validation

- User reports `go test ./... -count=1 -v -timeout 300s` passed on latest main. Accepted without rerun.
- No production code or test source changed. Documentation-only changes.
- CI ignored.

## Result

- Six fuzz command names: all verified present in the expected package test files.
- Fuzz campaign execution: pending.
- Native external BOS-bearing PS/EPS corpus: still 0 qualifying documents; BOS-10/CORPUS-03 remain open-evidence.
- Overall LanguageLevel 3 parsing 100%: not achieved or claimed.

## Next

Continue with Increment 3578: perform a normative difference audit for one finite PLRM slice at a time, starting with §3.14.1 / Table 3.25–3.26 field-by-field Binary Token representation and Parser-visible semantics. Do not repeat already-sufficient tests; add tests only for demonstrated gaps. In parallel, retain the requirement to run the six fuzz campaigns and to seek qualifying native BOS corpus evidence.