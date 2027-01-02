# Increment 2256 — Recover Windows full-suite test build from disk exhaustion

## Evidence
The reported `go test ./... -count=1 -v -timeout 10s` run failed during build artifact creation. The Windows linker could not extend `$WORK\\b136\\parser.test.exe`; compiler writes to package archives for `object` and `vm` also failed with `There is not enough space on the disk`.

## Assessment
This is a local disk/workspace capacity failure, not a source compile diagnostic or a failing assertion. Partial test output is not a successful suite. No production code change is justified by this report.

## Recovery
See `docs/CI_RECOVERY.md` Increment 2256. Redirect `GOTMPDIR`, `GOCACHE`, `TEMP`, and `TMP` to a volume with sufficient free space, verify the effective paths and free space, then run focused and full tests serially with `-p 1`. Check `GOMODCACHE` if it resides on a constrained volume; do not blindly delete module data.

## Status
- [x] Diagnose linker/compiler disk exhaustion.
- [x] Document Windows recovery procedure.
- [ ] Focused object tests on a roomy volume.
- [ ] Serial full `go test -p 1 ./...` run.
- CI results ignored per project instruction.
