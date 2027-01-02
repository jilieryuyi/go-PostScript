# Increment 5052 — SVG PNG cancellation after final base64 flush

## Problem

The embedded-PNG writer checks cancellation before writes and again after the base64 encoder is closed. The post-close check is important when cancellation occurs during the final buffered base64 quantum: all payload bytes may have been accepted, but the enclosing SVG resource must still not be finalized after cancellation.

## Change

- Add TestSVGPNGDataURIContextStopsAfterFinalBase64Flush to the existing render/render_test.go file.
- Use a one-pixel NRGBA fixture whose PNG length leaves a partial final base64 quantum buffered until encoder close.
- A test writer counts accepted data-URI payload bytes and cancels the context immediately after the complete base64 payload has been accepted.
- Assert writeSVGPNGDataURIContext returns context.Canceled, all expected payload bytes were accepted, and the closing quote is absent.

## Validation

- The user reported go test ./... -json -timeout=300s passed on parent HEAD 8888eaed750d24ecf31d8f7a41c7e0c1bff3f3c5.
- This regression was committed after that report. It has not been executed in a Go environment; focused and full-suite validation on the current HEAD remain pending.
- No test or CI result is inferred from the parent revision's pass.

## Scope

Test-only change. Production serialization code is unchanged. The test specifically protects the cancellation check after final base64 encoder flush and is colocated with existing SVG renderer tests.
