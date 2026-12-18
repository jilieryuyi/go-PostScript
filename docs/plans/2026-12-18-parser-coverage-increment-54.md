# Parser empty BOS object-table semantics — increment 54 — 2026-12-18

> Branch: main  
> Scope: distinguish a nil BOS object table from an allocated empty table during parser payload cloning.  
> Test organization: extend parser/parser_test.go only.

## Work items

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P54-01 | Audit nil versus non-nil empty BinaryObjectSequence.Objects handling | Completed | Confirm clone logic preserves nilness |
| P54-02 | Add direct clone regression test for non-nil empty Objects | Completed | Clone remains detached and Objects remains non-nil with len/cap 0 |
| P54-03 | Keep tests consolidated | Completed | No new test file |
| P54-04 | Run Parser tests and collect coverage | Pending | Requires a working Go test runner |
| P54-05 | Archive plan and rolling records | Completed | Increment 54 recorded |

## Verification boundary

The test and documentation are committed to main. Go tests and coverprofile have not run in this environment. No test-pass or coverage claim is made. CI runner infrastructure failures do not block further development.

## Next increment

Continue auditing Parser and Lexer boundary behavior, using explicit semantic distinctions and error paths rather than adding redundant test cases. The 100% statement-coverage target remains unverified.
