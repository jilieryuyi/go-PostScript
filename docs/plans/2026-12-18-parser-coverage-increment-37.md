# Parser atomic payload failure cursor invariants — increment 37 — 2026-12-18

> Branch: main
> Scope: ensure malformed atomic token payloads fail at their own source position without consuming the parser cursor.
> Test organization: extend parser/parser_test.go; no new test files.

## Work items

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P37-01 | Audit parseObject atomic validation path | Completed (static audit) | validateAtomPayload runs before cursor advancement |
| P37-02 | Add malformed payload matrix for every atomic kind | Completed (test added) | Integer, Real, Name, LiteralName, ImmediatelyEvaluatedName, String, Boolean, EncodedName, Null, Mark covered |
| P37-03 | Assert source-position preservation | Completed (test added) | SyntaxError.Position equals malformed token Start |
| P37-04 | Assert cursor rollback/no-consume invariant | Completed (test added) | Parser.pos remains zero for every malformed atom |
| P37-05 | Keep tests consolidated | Completed | Reuse parser/parser_test.go |
| P37-06 | Run Parser tests and generate coverprofile | Pending | Requires an allocated Go Actions runner or local execution |
| P37-07 | Archive plan and rolling records | Completed | Increment 37 recorded |

## Rationale

The parser already validates atom payloads before incrementing its token cursor. Existing tests verified malformed atom rejection through Parse and helper-level type checks, but did not directly lock down parseObject's source-position and cursor invariants for every atomic kind. This increment adds one table-driven test covering all ten atom kinds with malformed dynamic payload types.

## Verification boundary

The test source and plan are committed and read back from GitHub. Go test execution and coverprofile remain pending until a runner executes the workflow. No coverage percentage is claimed; Lexer / Parser 100% statement coverage remains unmeasured and unaccepted.


## Runner outcome

- Go CI #1424 (run 50255425926) failed before runner allocation. Jobs API reports runner_id=0 and steps=[]. No checkout or Go test command executed. P37-06 remains pending; this is an infrastructure allocation failure, not a source test result.
