# Increment 5896 — broaden PDF soft-mask sample coverage

## Change

- Expand the synthetic PDF soft-mask fixture from a 1x1 RGB image and one-byte alpha plane to a 2x2 RGB image with four distinct grayscale alpha samples.
- Exercise dimension matching and full decoded mask sample-count validation over a nontrivial alpha plane.
- This remains test-only coverage; PDF serialization behavior is unchanged.

## Validation

The latest root `debug.log` repeats the real Parsinta PDF page-selection regression successfully (`render 0.219s`, exit 0), but does not run the dedicated synthetic soft-mask test. The expanded synthetic test remains pending:

```sh
go test ./render -run '^TestPDFPageImageObjectValidatesSoftMaskStream$' -count=1 -timeout=120s
```
