# Increment 3566 — PLRM §3.2 ASCII lexical assertion audit

Date: 2026-12-24
Repository: jilieryuyi/go-PostScript
Target branch: main

## Objective

Complete an assertion-level audit of ASCII-01 through ASCII-12 in `docs/POSTSCRIPT_PARSING_REQUIREMENTS.md`, using PLRM §3.2.2 and the exact lexical productions. Distinguish lexical grammar from implementation-range policy and verify source-position behavior without adding duplicate tests.

## Work items

- [ ] For each ASCII row, map the normative clause to the exact scanner helper/branch and the named test subtests that assert it.
- [ ] Verify six whitespace bytes and CR/LF/CRLF accounting; comment termination and token separation; delimiter/regular-character classification.
- [ ] Verify decimal and radix numeric grammar, exponent variants, malformed numeric lookalikes, and overflow/range policy separation.
- [ ] Verify literal-string nesting, escapes, octal maximum-three-digit behavior, and physical line continuation; distinguish escaped `n`/`r` data from actual line-ending continuation.
- [ ] Verify hex-string odd-nibble and malformed-input rules; ASCII85 alphabet, tuple overflow, partial tuple, terminator, and whitespace rules.
- [ ] Verify names, `#xx` escapes, executable/literal/immediately-evaluated attributes, and all composite delimiter boundaries.
- [ ] Verify source spelling, byte offsets, line/column, EOF, and diagnostic positioning across mixed newline conventions.
- [ ] Add only a demonstrably missing assertion in existing `lexer/lexer_test.go`; no new test file.
- [ ] Update ASCII-01…ASCII-12 with precise PLRM subclause references and assertion evidence; record any policy deviation explicitly.

## Acceptance criteria

- Each row has an exact PLRM citation, implementation mapping, and one or more direct assertions.
- Every cited test name exists and the relevant assertion is inspected, not merely its declaration.
- No grammar rule is confused with the implementation's numeric value range.
- No duplicate test is added when existing subtests already establish the requirement.
- Any remaining gaps are finite and actionable; no overall 100% claim.

## Validation and constraints

- User reports latest-main `go test ./... -count=1 -v -timeout 300s` passed; do not rerun absent a new test/code change.
- Work directly on `main`; ignore CI results.
- Preserve consolidated module test files.

## Findings and implementation update

- PLRM Third Edition §3.2.2 (printed p. 27 and pp. 31–32) treats `#` as an ordinary regular name character; PostScript does not define PDF-style `#xx` decoding.
- Lexer behavior was already correct. The file-form `token` path had a VM-only `decodeFileTokenName` post-processing step that violated scanner parity.
- Removed that transformation in `vm/operator.go`; amended the existing VM test table to assert literal `/A#20B` and executable `A#20B` both preserve the exact name bytes.
- Added stable requirement MIX-05. Matrix now has 66 rows; current 117 unique named test references all resolve to declarations in the consolidated Lexer/Parser/VM test files.
- Production commit: `c96168849c518aa0a82bc7e7d0d24606b790c7f6`. Test commit: `fcc85bbdeb0d8022cd2207c75712fec902bcc8be`.

## Remaining work

- [ ] User local full-suite validation for the code/test commits above.
- [ ] Continue assertion-level audit of ASCII-01 through ASCII-12 beyond name handling.
- [ ] Identify any further cross-entry-point lexical divergence without conflating PDF and PostScript syntax.

## Status

IMPLEMENTED / VALIDATION PENDING — await user local full-suite feedback; CI ignored.
