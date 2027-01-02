# Increment 5924 — image-source execution-budget fixture

## Latest supplied test evidence

The root `debug.log` at HEAD `a73306b` contains one command:

```sh
go test ./render -run '^TestEPSRepositoryCorpusPNGReferenceCoverage$' -count=1 -v -timeout=600s
```

It passes in 80.63 seconds. The log does not contain the VM planar procedure regressions or parser corpus manifest checks, so those remain unverified.

## Test correction

The existing image procedure budget test used `{ <> }`. An empty string is the documented early-EOF signal for an image data-source procedure; the implementation correctly treats it as a completed, prematurely terminated source rather than rescheduling it until the execution budget is exhausted. The fixture therefore did not represent an execution-budget exhaustion case.

Changed the fixture to `{ { } loop }`, which never returns a string and must be stopped by the interpreter's execution limit. The assertion remains strict: `ErrExecutionLimit` and an empty operand stack. No production code or expected runtime semantics were weakened.

## Validation pending

Run the focused VM regression group and parser corpus manifest checks listed in `DEVELOPMENT_STATUS.md`. This environment cannot execute the repository's Go tests; no local pass is claimed.
