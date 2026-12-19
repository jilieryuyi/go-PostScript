# Increment 1226 — Lexer token-boundary audit

Date: 2026-12-20
Branch: main
Base HEAD: 76cf220ab5ac0f2e697d8b106c844660a2334e6d

## Objective
Review PostScript lexical boundaries among whitespace, comments, delimiters, executable names, slash-prefixed names, and binary-token introducers.

## Findings
- `Next` dispatches binary introducers (0x80–0x9f) before ordinary delimiter dispatch, so introducers cannot be swallowed as ordinary word starts.
- `scanWord` and `scanName` both stop before delimiters/whitespace and before binary-token introducers; the binary token is then parsed on the next call.
- The delimiter set is the PostScript set `()<>[]{}/%`; all six whitespace bytes are recognized separately.
- Comment scanning stops at CR, LF, or Form Feed. The common whitespace path then consumes the line terminator; CRLF accounting is delegated to `advance`.
- Existing grouped regressions cover comment separation, all whitespace/comment line endings, delimiter transitions, empty and immediately-evaluated names, malformed name escapes, every binary introducer, high bytes outside the introducer range, and token source offsets.
- Reviewed the exhaustive byte grammar test and fuzz properties for token spans, forward progress, and arbitrary byte input.
- No reproducible current-main boundary defect was identified. Existing tests already cover the apparent edge cases; no speculative source change is justified.

## CI
- Canonical run #3351 (ID 50555155724): `queued` for SHA `a4516838dff463e1bc3b00c1c4806b2e35cf6c06`.
- Job 155992811266: `queued`, 0 steps; no runtime logs or coverage artifact.
- This increment changes documentation only and does not trigger the push path-filtered CI workflow.

## Checklist
- [x] Verify main HEAD and canonical CI state.
- [x] Audit whitespace and delimiter definitions.
- [x] Audit comment termination and CRLF/Form Feed accounting.
- [x] Audit executable, literal, and immediately-evaluated name boundaries.
- [x] Audit binary-token introducer boundaries and byte-domain tests.
- [x] Archive findings and update development tracking files.
- [ ] Run current-main tests, exact coverage, race, fuzz, and vet when a runner is available.
- [ ] Fix any concrete failures or uncovered statements established by actual execution.

## Next increment
Increment 1227: audit string and hexadecimal-string token boundaries, including nested parentheses, escaped delimiters, line continuation, odd hex nibbles, whitespace bytes, and termination/error source positions. Keep regression cases grouped in lexer/lexer_test.go.
