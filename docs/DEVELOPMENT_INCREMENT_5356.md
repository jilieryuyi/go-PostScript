## Increment 5356 — ImageType 1 component-procedure early EOF

- [x] Confirm the corrected ImageType 1 multiple-source cross-backend regression passed in the latest root `debug.log` (`render 2.598s`, exit 0).
- [x] Add a 2×2 DeviceRGB fixture with one complete string-backed plane and two procedure-backed planes that each return one complete row followed by an empty string.
- [x] Assert common-row pixels and transparent remainder in PNG/SVG, JPEG white compositing, and PDF RGB/soft-mask samples.
- [x] Run the focused early-EOF regression successfully (`render 2.692s`, exit 0).
- **Status: REGRESSION ADDED / VERIFIED.**
