# Increment 5833 — fix ImageType 1 file-source byte-limit type mismatch

- Read the latest root `debug.log` at main commit `82b5ae0a3a58ad5900d59f17cc275e28d2f4537f`.
- The attempted focused VM test did not reach test execution: compilation failed at `vm/graphics_operator.go:1811` because an `int` byte count was compared directly with the `int64` raster limit.
- Correct the guard with an explicit widening conversion after the positive check. The caller already validates the packed payload as an `int64` against the same limit before converting to `int`.
- The ImageType 1 file-backed DataSource implementation and its integration regression remain otherwise unchanged.
- **Validation pending:** `go test ./vm -run '^TestImageDictionaryReadsBoundedFileDataSourceAndFinishesFilter$' -count=1 -timeout=60s`. The GitHub editing environment cannot execute Go tests.
