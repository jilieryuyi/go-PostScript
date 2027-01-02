# ASCII85 PostScript whitespace correction increment 32 — 2026-12-18

> Branch: `main`
> Scope: correct the ASCII85 fuzz oracle to match the PostScript whitespace grammar.
> Test organization: extend the existing `lexer/lexer_test.go`; do not add a test file.

## Work items

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| L32-01 | Compare ASCII85 fuzz whitespace set with `isWhite` and PostScript lexical whitespace | Completed (static audit) | Only NUL, HT, LF, FF, CR, and Space are classified as whitespace |
| L32-02 | Remove VT from the generated whitespace inserted into ASCII85 payloads | Completed (code updated) | Fuzz target uses exactly the six PostScript whitespace bytes |
| L32-03 | Add a regression asserting VT is not silently discarded | Completed (code updated) | ASCII85 input containing VT is rejected |
| L32-04 | Keep related ASCII85 tests consolidated | Completed | Reuse `lexer/lexer_test.go`; no new test file |
| L32-05 | Execute Lexer tests, fuzz seeds, and generate coverprofile | Pending | Requires a working Go execution runner |
| L32-06 | Update rolling plan, status, coverage, and development log | Completed | Increment 32 recorded in all rolling documents |

## Finding and change

The previous increment's fuzz target inserted VT (`0x0B`) and described it as PostScript whitespace. That is incorrect: PostScript whitespace consists of NUL, HT, LF, FF, CR, and Space. The production `isWhite` implementation already uses this six-byte set and should remain unchanged.

The fuzz generator now inserts exactly those six bytes. A regression case verifies that VT inside ASCII85 data is rejected rather than stripped as whitespace.

## Verification boundary

The source edits are recorded and will be read back from GitHub. Go tests, fuzz execution, and coverprofile generation remain pending until a runner actually starts executing steps. A workflow startup failure is not a source test result. Lexer / Parser 100% statement coverage remains unmeasured and unaccepted.


### Runner result

- Go CI #1418 (Run `50253933619`) and Runner Diagnostic #825 (Run `50253933625`) both completed with failure before allocating a runner; their Jobs API records `runner_id=0` and `steps=[]`.
- No checkout, Go setup, test, fuzz, or coverage command ran. L32-05 remains pending; this is a runner allocation failure, not a source test failure.
