# Increment 2257 — Verify Windows temp relocation after repeated disk exhaustion

## Evidence
The repeated `go test ./... -count=1 -v -timeout 10s` output again reports Windows linker failure extending `parser.test.exe` and compiler failures writing `object` and `vm` archives due to insufficient disk space. It contains no source diagnostic or failing assertion.

## Assessment
The reported command is still the original parallel invocation; it does not demonstrate that the Increment 2256 serial build and temp/cache relocation steps were applied. Creating a directory alone does not redirect Go's temporary workspace.

## Changes
- Added a same-shell PowerShell setup for `TEMP`, `TMP`, `GOTMPDIR`, and `GOCACHE`.
- Added `[System.IO.Path]::GetTempPath()` and free-space checks as a hard preflight gate.
- Added explicit exit-code checks around focused object and serial full-suite tests.

## Status
- [x] Repeated failure classified as local storage exhaustion.
- [x] Recovery preflight documented.
- [ ] User supplies preflight output showing temp/cache on a roomy volume.
- [ ] Focused object tests and serial full suite complete successfully.
- No source edits; CI results ignored.
