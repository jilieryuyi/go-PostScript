# Increment 4422 — PDF compressed-stream test fixtures

- **Status:** PARTIAL. Updated stale PDF validation test fixtures; execution has not yet been verified in this environment.
- `TestValidatePDFResourceObjectTypes` now derives the expected RGB and soft-mask `/Length` values from the actual zlib-compressed sample buffers instead of hard-coded lengths from an older fixture.
- The wrong soft-mask stream-length case now mutates the real compressed alpha stream by increasing its declared length by one byte. This ensures the mutation reaches the intended stream-boundary validation rather than failing because the old empty-stream fixture no longer exists.
- Production PDF validation is unchanged and remains strict.
- **Verification:** Not run. This environment's local container cannot resolve `github.com`, so `gofmt`, the focused tests, and `go test ./... -json -timeout=300s` could not be run. The two user-reported failures are not yet confirmed fixed.
- **Next:** Run `go test ./render -run 'TestValidatePDFResourceObjectTypes' -count=1`, then the full suite. If the focused test exposes another failure, fix the fixture or production root cause without weakening validation.

