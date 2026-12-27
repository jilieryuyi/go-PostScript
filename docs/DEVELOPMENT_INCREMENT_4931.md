# Increment 4931 — correct truncated inline-image regression fixture

## Failure
The user reported `TestPDFContentTokensRejectTruncatedInlineImagePayload` failing because the parser returned nil error.

## Root cause
The test payload was `payload without an EI marker`. The substring `EI` is preceded and followed by whitespace, so it is a syntactically valid inline-image end marker according to the scanner's current token-boundary rule. The test accidentally supplied a terminator while claiming to test truncation.

## Fix
Changed the fixture to `payload without a terminator`, which contains no `EI` marker. The production scanner behavior is unchanged.

## Validation
- Updated test committed to remote `main`.
- Focused and full test suites remain pending on this exact revision.
- **Status: TEST FIX IMPLEMENTED / SOURCE REVIEWED / VALIDATION PENDING.**
