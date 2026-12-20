# Increment 1530 — BOS runtime execution-context integration

- Branch: `main`
- Status: **IN PROGRESS — PLAN RECORDED; TEST IMPLEMENTATION PENDING**
- Goal: validate Binary Object Sequence execution through the complete `ParseSource → object.Convert → vm.Interpreter.Execute` pipeline, rather than relying only on lexer/parser structural tests and VM tests with hand-built objects.

## Scope

1. Build a minimal, valid, byte-exact BOS source fixture in the existing VM test module (no separate test file).
2. Verify a top-level BOS executes its executable array contents and produces the expected operand-stack result.
3. Verify a BOS nested in an ASCII procedure is not executed when the procedure literal is first parsed/converted and placed on the operand stack; it executes only after that procedure is explicitly invoked.
4. Exercise the actual public parser and object conversion APIs so token framing, AST materialization, executable attributes, object conversion, and VM scheduling are covered together.
5. Keep the fixture small and constructed from documented PLRM BOS framing; do not copy third-party binary content or claim this synthetic fixture is a native real-world sample.

## Acceptance criteria

- [ ] Regression test added to existing `vm/vm_test.go`; no new test file.
- [ ] The top-level BOS test verifies the result of executable contents.
- [ ] The nested-procedure test verifies deferral until procedure invocation.
- [ ] Test helper encodes BOS header and object records explicitly and documents offsets/lengths.
- [ ] `gofmt`, `go test ./...`, 100% Lexer/Parser statement coverage gates, Race, all three Fuzz targets, and Vet pass in hosted CI.
- [ ] Development plan/status/log updated with exact validation SHA and CI run.
- Status remains **IN PROGRESS** until the complete hosted CI run passes.

## Technical basis

PLRM Third Edition §3.14.2 describes a BOS as an executable array whose execution is immediate when encountered directly, but whose special immediate treatment does not apply when the sequence occurs in a deferred context such as an ASCII procedure. This increment validates the repository's existing parser/object/VM pipeline against that distinction; it does not change semantics unless the regression demonstrates a concrete failure.

## Guardrails

- Work directly on `main`; do not create or switch branches.
- Preserve grouped tests: VM integration belongs in `vm/vm_test.go`.
- Do not change production code without a regression demonstrating a defect.
- Do not treat a synthetic in-test byte sequence as external corpus evidence.
- Monitor CI and repair any failure before completion.
