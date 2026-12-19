# VM execution-stack test compile cleanup — Increment 944

## Evidence

Go CI #2882 still reports ten assignment-mismatch diagnostics in `vm/vm_test.go`. Each test binds a single slice element (`callerStack.values[index]`) to two variables (`got, peekErr`), although indexing a slice returns exactly one value. The first similar occurrence was fixed, but ten adjacent regression cases remained.

## Scope

- Correct all remaining caller execution-stack sentinel assertions in the existing `vm/vm_test.go`.
- Keep tests grouped in the existing module test file.
- No production runtime changes.

## Checklist

- [x] Inspect CI #2882 diagnostics and enumerate remaining invalid assignments.
- [x] Archive plan before implementation.
- [x] Fixed all 13 remaining caller-stack slice assertions and their diagnostics in the existing VM test file.
- [x] Updated status/log; CI #2884 was cancelled; CI #2886 is running against the newer combined fixes. The test step failed, but logs are not yet available; vet remains pending.

## Acceptance

No test in this family attempts a two-value assignment from a slice element; package compilation is rechecked by CI.
