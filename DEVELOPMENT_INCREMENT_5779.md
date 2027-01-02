# Increment 5779: correct transformed rlineto currentpoint regression

- Reviewed the newly supplied root `debug.log`. It records:
  - `go test ./graphics -run '^TestRLineTo' ...`: PASS.
  - The real `time-duration-60` EPS-to-PNG corpus regression: PASS.
  - The VM integration test: FAIL because it expected device-space coordinates from PostScript `currentpoint`.
- The failure was a test expectation error, not evidence of a renderer defect. `operatorCurrentPoint` intentionally applies the inverse CTM and returns user-space coordinates. With CTM `[2 0 0 3 10 20]`, `1 2 moveto 4 5 rlineto currentpoint` must return user-space `(5,7)`; the stored path endpoint must be device-space `(20,41)`.
- Corrected the VM integration regression to assert both coordinate spaces independently.
- **Validation pending after correction:** `go test ./vm -run '^(TestGraphicsOperatorRelativeLineTo|TestGraphicsOperatorRelativeLineToPreservesOperandsOnError|TestGraphicsOperatorNamesAreRegistered)$' -count=1`.
- The log's graphics and real-EPS passes apply to the prior checkout before this test-only correction. The corrected VM assertion has not yet been rerun.
