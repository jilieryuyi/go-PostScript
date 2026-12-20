# Increment 1532 — BOS recursive and shared-array mutation semantics

- Branch: `main`
- Status: **PLANNED**
- Goal: verify that the BOS array identity preserved by increment 1531 remains correct for recursive graphs and observable mutation, not only `eq`.

## Scope

1. Add tests to existing `vm/vm_test.go`; do not create a new test file.
2. Verify a self-referential BOS array returns itself through `0 get`, and that PostScript `eq` observes the same runtime object.
3. Verify two references to one BOS array share mutations: write through one alias and read the updated value through the other.
4. Keep a distinct-array control proving mutation through one object does not change another equal-content array.
5. Exercise the public `parser.ParseSource → object.Convert → vm.Interpreter.Execute` pipeline and standard PostScript operators.
6. Change production code only if one of these tests exposes a concrete defect.

## Acceptance criteria

- [ ] Self-referential BOS array identity is preserved through conversion and VM `get`.
- [ ] Shared BOS aliases observe the same mutation.
- [ ] Distinct equal-content BOS arrays remain independently mutable.
- [ ] Tests remain grouped in existing `vm/vm_test.go`; no new test file.
- [ ] `gofmt`, `go test ./...`, Lexer/Parser 100% statement coverage gates, Race, all three Fuzz targets, and Vet pass in hosted CI.
- [ ] Final main SHA and CI run recorded in this plan and development records.

## Guardrails

- Work directly on `main`; do not create or switch branches.
- Preserve the bounded parser materialization behavior and conversion depth limit.
- Test observable PostScript behavior rather than relying only on internal pointer inspection.
- No production changes without a failing regression.
- Monitor CI and repair failures before marking the increment complete.
