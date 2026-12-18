# Lexer opaque-CR continuation state — increment 52 — 2026-12-18

> Branch: main  
> Scope: cover the pending-CR state when an opaque binary payload ends immediately after CR and the following source byte is not LF.  
> Test organization: extend lexer/lexer_test.go only; do not create a module-specific test file.

## Work items

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| L52-01 | Audit opaque CR/LF boundary behavior in advanceOpaque and advance | Completed | Confirm the pendingCR path distinguishes LF from a non-LF continuation |
| L52-02 | Cover non-LF continuation through ordinary advance | Completed | Following byte advances column normally and clears pendingCR |
| L52-03 | Cover non-LF continuation through advanceOpaque | Completed | Opaque continuation advances column normally and clears pendingCR |
| L52-04 | Verify subsequent LF starts the next line | Completed | Position after CR, non-LF byte, LF matches exact offset/line/column |
| L52-05 | Keep Lexer tests consolidated | Completed | Extend lexer/lexer_test.go only |
| L52-06 | Run Lexer tests and collect coverage | Pending | Requires a working Go test runner |
| L52-07 | Archive plan and rolling records | Completed | Increment 52 recorded |

## Verification boundary

The regression test and plan are committed to main. Go tests and coverprofile have not run in this environment. No coverage percentage is claimed. CI runner allocation failures do not block the next development increment.

## Next increment

Continue the Lexer/Parser statement-coverage audit from concrete uncovered branches; keep 100% as the target, but do not infer coverage from static inspection or unexecuted tests.
