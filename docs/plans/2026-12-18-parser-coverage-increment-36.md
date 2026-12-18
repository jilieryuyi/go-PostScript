# Parser atom-payload helper non-atomic kind matrix — increment 36 — 2026-12-18

> Branch: main
> Scope: directly exercise the non-atomic fallback of validateAtomPayload without changing parser semantics.
> Test organization: extend parser/parser_test.go; no new test files.

## Work items

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P36-01 | Audit validateAtomPayload caller and responsibility | Completed (static audit) | parseObject validates atom kinds; structural/unknown kinds are handled by parseObject dispatch |
| P36-02 | Cover all structural token kinds in helper fallback | Completed (test added) | EOF, Illegal, delimiters, BOS, homogeneous array do not produce atom-payload errors |
| P36-03 | Cover unknown token kind in helper fallback | Completed (test added) | Unknown kind is ignored by helper and remains rejected by parseObject |
| P36-04 | Keep coverage tests consolidated | Completed | Reuse parser/parser_test.go |
| P36-05 | Run Parser tests and generate coverprofile | Pending | Requires a functioning Go runner or local execution environment |
| P36-06 | Archive plan and rolling records | Completed | Increment 36 recorded |

## Rationale

validateAtomPayload intentionally validates only the payload representation of atom kinds. Its default branch returns nil for non-atomic tokens; parseObject owns structural dispatch and unknown-kind rejection. The existing direct helper test exercised ArrayStart only. This increment adds a table-driven matrix for EOF, Illegal, all composite delimiters, BinaryObjectSequence, HomogeneousNumberArray, and Kind(255), passing a deliberately unrelated payload to prove the helper does not misclassify these tokens as atoms.

## Verification boundary

The test source and plan are committed and read back from GitHub. Go test execution and coverprofile remain pending until a runner executes the workflow. No coverage percentage is claimed; Lexer / Parser 100% statement coverage remains unmeasured and unaccepted.
