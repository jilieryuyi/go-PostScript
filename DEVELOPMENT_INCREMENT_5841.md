# Increment 5841 — implement file status for streamed EPS cleanup

## Latest test evidence

- Read the latest root `debug.log`: the dictionary literal and lazy FlateDecode regressions pass, but the real `eps/icons/outline/brand-parsinta.eps` integration test fails at the Cairo prolog helper with `vm: undefined name: status`.
- The fixture defines `cairo_flush_ascii85_file { cairo_ascii85_file status { cairo_ascii85_file flushfile } if }`; the VM already supports `flushfile` but had no `status` operator.

## Changes

- Registered the PostScript `status` operator.
- The operator validates a file operand and replaces it with a boolean indicating whether the file remains open; a closed file yields false without an I/O error.
- Added open/closed and invalid-operand regression coverage in the existing VM filter/file-operator test group.

## Validation

Local validation is pending. The real EPS integration test remains the acceptance check; no render pass is claimed.
