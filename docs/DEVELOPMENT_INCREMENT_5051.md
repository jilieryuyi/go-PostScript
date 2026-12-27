# Increment 5051 — final SVG PNG base64 flush short-write regression

## Problem

The SVG PNG data-URI writer already tested destination errors during the final base64 flush. It did not separately verify the io.Writer contract when the destination accepts only part of that final base64 quantum and returns a short count with a nil error.

## Change

- Add TestWriteSVGPNGDataURIPropagatesFinalBase64FlushShortWrites in the existing render/render_test.go module test file.
- Use a one-pixel NRGBA fixture whose encoded PNG length is not divisible by three, ensuring the base64 encoder buffers a final quantum until Close.
- Set the short writer's accepted-byte budget to the SVG data-URI prefix plus all complete base64 quanta. The final buffered quantum therefore encounters a zero-progress write with nil error.
- Assert that the API returns io.ErrShortWrite, preserves exactly the accepted prefix, and does not append the closing quote.

## Validation

- The user reported go test ./... -json -timeout=300s passed on parent HEAD 5d60107ff2df99ff343bc73aeb88d1f232ce7a63.
- This new regression was committed after that report. It has not been executed in a Go environment; focused and full-suite validation on the current HEAD remain pending.
- GitHub file-editing tools do not provide a Go execution environment, so no local test result is claimed.

## Scope

Test-only change. Production SVG serialization behavior is unchanged. The test closes the final-base64-flush short-write coverage gap without creating a new test file.
