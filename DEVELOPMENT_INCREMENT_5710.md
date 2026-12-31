# Development Increment 5710: Reset text paint snapshots without resetting text state

## Change

Added `TestDrawImageDataPartialDeviceNResetPaintOperationsClearsTextSnapshots` in `graphics/devicen_test.go`.

The test paints a Helvetica glyph, captures its text-operation snapshot and current text position, then resets paint operations. It verifies that:

- Text, vector, and image paint snapshots are all cleared.
- The selected font and current text position survive the reset.
- A subsequent `Show` succeeds and records only the new text.
- The new text operation sequence is greater than the pre-reset text operation sequence.

This covers the text-paint portion of the page-snapshot lifecycle alongside the existing vector and DeviceN image reset tests.

## Validation

Run the focused test locally:

```sh
go test ./graphics -run '^TestDrawImageDataPartialDeviceNResetPaintOperationsClearsTextSnapshots$' -count=1 -timeout=60s
```

The test result is pending the next local test run; no passing result is claimed here.
