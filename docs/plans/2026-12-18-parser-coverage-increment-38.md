# Parser BOS UTF-8 payload length semantics — increment 38 — 2026-12-18

> Branch: main
> Scope: lock down byte-length metadata semantics for BOS name, immediately evaluated name, and string objects.
> Test organization: extend parser/parser_test.go; no new test files.

## Work items

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P38-01 | Audit binaryObjectNode payload-length validation | Completed (static audit) | Types 3, 5, 6 compare metadata with len(string), i.e. bytes |
| P38-02 | Add multibyte UTF-8 exact-byte-length acceptance cases | Completed (test added) | Name, immediately evaluated name, and string accept 2/3/4-byte values |
| P38-03 | Reject rune-count metadata for multibyte values | Completed (test added) | Incorrect lengths 1 for é/界/🙂 rejected |
| P38-04 | Assert successful AST preserves UTF-8 value | Completed (test added) | AtomNode retains original string payload |
| P38-05 | Keep tests consolidated | Completed | Reuse parser/parser_test.go |
| P38-06 | Run Parser tests and generate coverprofile | Pending | Requires an allocated Go Actions runner or local execution |
| P38-07 | Archive plan and rolling records | Completed | Increment 38 recorded |

## Rationale

BOS character data lengths are byte counts, not Unicode code-point counts. `binaryObjectNode` validates name (types 3 and 6) and string (type 5) metadata with `len(value)`. This increment adds positive and negative multibyte UTF-8 cases so future refactors do not accidentally replace byte length with rune count.

## Verification boundary

The test source and plan are committed and read back from GitHub. Go test execution and coverprofile remain pending until a runner executes the workflow. No coverage percentage is claimed; Lexer / Parser 100% statement coverage remains unmeasured and unaccepted.


## Runner outcome

- Go CI #1425 (run 50255686736) failed before runner allocation. Jobs API reports runner_id=0 and steps=[]. No checkout or Go test command executed. P38-06 remains pending; this is an infrastructure allocation failure, not a source test result.
