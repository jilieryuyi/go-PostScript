# Increment 4932 — reject incomplete inline-image dictionaries

## Failure context
The user again reported `TestPDFContentTokensRejectTruncatedInlineImagePayload` returning nil error after the fixture had been corrected. The fetched parent `main` contained the corrected fixture, so the issue was investigated in the parser rather than assuming a stale checkout.

## Root cause found
The inline-image scanner had a successful fall-through when its dictionary loop reached EOF without recognizing a top-level `ID`. It also silently accepted unexpected top-level closing delimiters. These fail-open exits could conceal malformed inline-image syntax before the payload scan was reached.

## Changes
- Return an `ErrInvalidOptions`-wrapped error when dictionary scanning reaches EOF before `ID`.
- Return an error for unexpected top-level closing/procedure delimiters.
- Add context-aware tests for missing `ID` at EOF, an unmatched `]`, and an unexpected `>>`.
- Keep the existing payload-level missing-`EI` error behavior.

## Validation
- Production source and regression tests committed to remote `main`.
- The user's failing test result is the parent-revision failure baseline.
- Focused and full test suites remain pending on this exact revision.
- **Status: IMPLEMENTED / SOURCE REVIEWED / VALIDATION PENDING.**

## Next
Re-run the failing regression first, then the full suite. If it still fails, capture the exact checked-out HEAD and the local inline-image scanner implementation to resolve any source mismatch.
