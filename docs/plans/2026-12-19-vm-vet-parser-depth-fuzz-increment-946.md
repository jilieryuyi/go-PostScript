# VM Vet type mismatch and Parser depth fuzz boundary panic — Increment 946

## Evidence

CI #2886 completed with:
- `go vet`: `vm/vm_test.go:23531:39` compares `context.Steps()` (uint64) with an int expression.
- `FuzzParserCompositeDepthBoundaries/seed#4`: panic indexing `positions[maxDepth]` in the BOS over-limit branch. In BOS mode, the expected error position is `bosPosition`; the current code indexes the shorter composite-position slice before overriding it.

## Scope

- Convert the expected VM step count to uint64 in the existing VM test.
- Select BOS error position before indexing composite positions in the existing Parser fuzz test.
- No production behavior changes and no new test files.

## Checklist

- [x] Retrieve completed CI #2886 logs and identify exact source lines.
- [x] Archive plan before implementation.
- [ ] Fix VM Vet type mismatch.
- [ ] Fix Parser depth fuzz test out-of-range access.
- [ ] Update development plan/status/log and inspect the next CI run.

## Acceptance

The two deterministic test/tooling defects are removed without weakening assertions or changing runtime behavior. CI must verify formatting, tests, coverage, race, fuzz, and Vet; no pass is claimed before results arrive.
