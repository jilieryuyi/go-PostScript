# Increment 4432 — parse PDF Flate stream EOLs and syntax-scoped lengths

- **Status:** IMPLEMENTED; runtime verification pending.
- **Baseline validation:** the user reports `go test ./... -json -timeout=300s` passed on the preceding Increment 4431 revision (3e3691bbc9e3e53ca18b9068a41fea3a91bae3e0).
- Audited the PDF resource validator and found that Flate stream extraction still assumed the literal LF-only marker `\nstream\n`, despite the validator's other EOL handling and PDF syntax allowing CR, LF, or CRLF after the `stream` keyword.
- Added a shared stream-start locator that finds the `stream` keyword only at a PDF syntax position and with a valid left token boundary, requires CR/LF/CRLF immediately after it, and returns the first payload byte for both validation and decoding.
- Changed Flate decoding to locate the executable `/Length` token rather than using an unrestricted byte search, avoiding a commented-out `/Length` decoy before the actual dictionary key.
- Added regression coverage for CRLF and CR-only stream delimiters, plus a commented-out `/Length` string inside the image dictionary.
- Kept strict `/Length` accounting, endstream token-boundary checks, and rejection of trailing compressed bytes unchanged.
- **Validation:** no Go tests were run after these changes in this environment. The baseline full-suite pass predates this increment; run the focused PDF resource test and full suite on the latest main.
- **Commits:** 63b0662905fe5482fff6d2a951d2ad04aa2a4362 (stream EOL parsing), de48b18f97a782ef735f1a254493186e5ab36301 (use parsed stream boundary), 1911040a6cd953fadb123d98fa349d4155c52ca9 (correct rune literals), a11f1992bbcdb794003b161a8fa8b05ea4b13283 (syntax-scoped length lookup), 284617af6bc53d3e2f3bc82ad757ff24112735f6 and 2f80e600752faf719b7acbf354e903c461a6928a (regression tests), 9a63dcb257b7f12703571629d1a3f78fda34809d (keep decoy comment inside dictionary).
- **Next:** run `go test ./render -run '^TestValidatePDFResourceObjectTypes$' -count=1`, then the full suite; address any parser or fixture failures before extending the PDF validator.
