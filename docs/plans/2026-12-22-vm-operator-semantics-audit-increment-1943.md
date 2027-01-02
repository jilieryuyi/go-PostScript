# Increment 1943 — VM operator registry and language-semantics audit

## Scope
Audit built-in registration, registry execution contract, numeric/logical operators, and control-flow scheduling and cleanup.

## Findings
- Standard registry construction uses checked registration and currently exposes 109 built-ins. Registration rejects empty names, nil callbacks, and duplicates; Names returns a sorted snapshot. Registry locking protects concurrent registration, lookup, enumeration, and dispatch while callback invocation occurs outside the lock.
- Execute rejects nil registry/context/operand stack and unknown operators before consuming a budget unit; successful dispatch admission consumes one Tick. Callback panics are converted to operator-scoped errors. Existing tests cover concurrent registration/read/execute, callback reentrancy, panic recovery, and budget boundaries.
- systemdict initialization derives operator visibility from registry Names and tests verify the registry/systemdict size relationship.
- Integer add/sub/mul use exact big-integer intermediates and retain int64 when representable, promoting overflow to finite real. Mixed/real arithmetic rejects malformed/non-finite operands and non-finite results; div and idiv/mod validate zero divisors, including MinInt64/-1 overflow.
- Relational comparison uses exact rational representations for mixed integer/real operands. Equality handles mixed numeric identity and composite identity. Logical operators distinguish boolean and integer domains; bitshift handles signed extension, widths >=64, and MinInt64 shift counts without negation overflow.
- Unary math validates operand domains and finite results; round handles halfway values and signed zero. Random operators are context-local and preserve state on failure.
- if/ifelse/repeat/for/forall/loop/exit/stop/stopped preflight execution-stack capacity and scope requirements. Existing tests cover nested marker selection, exit/stop targeting, exact-capacity boundaries, error cleanup, budget exhaustion, and interpreter reuse.
- Existing regression coverage is consolidated in vm/vm_test.go. No evidence-backed defect or material regression gap was identified, so no speculative source/test edits or new test files were made.

## CI and validation
- Latest visible Actions runs remain queued on earlier source SHAs.
- Go CI push path filters include Go source, module files, workflows, and parser corpus; this documentation-only increment does not trigger it.
- No local Go tests were executed or claimed.
- [ ] Local gofmt, focused/full tests, Race, configured Fuzz, Vet, and hosted CI acceptance.

## Status
Audit complete; validation pending.
