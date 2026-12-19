# Increment 1222 — CI runner allocation follow-up

Date: 2026-12-20
Branch: main
Base HEAD: a4516838dff463e1bc3b00c1c4806b2e35cf6c06

## Goal
Verify whether the concurrency correction restored CI execution, and classify the remaining blocker without making speculative workflow or source changes.

## Evidence
- Latest Go CI run: https://github.com/jilieryuyi/go-PostScript/actions/runs/50555155724
- Run ID: 50555155724; head SHA: a4516838dff463e1bc3b00c1c4806b2e35cf6c06; status: queued.
- Its only job (155992811266) is also queued and has no steps or start timestamp.
- The run remains queued after the previous concurrency change. Older same-ref queued runs are cancelled, but GitHub still has not allocated a hosted runner to the current job.
- No artifacts exist for this run. Job-log retrieval returns NOT_FOUND because no runner log blob has been produced.
- Current test files remain grouped by module: lexer/lexer_test.go, parser/parser_test.go, object/{dictionary,object}_test.go, vm/vm_test.go.

## Assessment
- The previous concurrency change correctly supersedes stale same-ref runs, but does not itself allocate a hosted runner.
- Current evidence points to runner scheduling/allocation, not a Go compile/test failure. There is no current-source test output to diagnose.
- Do not change runner labels, downgrade the runner image, disable tests, or copy historical failures without evidence that such a change addresses this repository's current condition.
- No parser/lexer source modification is justified by the available evidence in this increment.

## Checklist
- [x] Verify latest main SHA and workflow run SHA match.
- [x] Verify the current run and its only job remain queued.
- [x] Confirm no job steps, logs, or artifacts exist.
- [x] Confirm test files remain grouped by module.
- [x] Archive the runner-allocation assessment and update progress documents.
- [ ] Obtain a hosted runner and run gofmt, go test ./..., Lexer/Parser statement coverage, race, fuzz, and vet.
- [ ] Fix any reproducible current-source failure and add regression tests in the existing module test file.

## Next increment
Increment 1223: continue implementation-level review of the lexer/parser contract and seek executable validation through the canonical CI. Keep the runner-allocation limitation separate from source correctness; no coverage claim until a current-main coverage profile is available.
