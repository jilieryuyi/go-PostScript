## Increment 5360 — preserve Decode and Interpolate for planar sources

- [x] Add a mixed string/procedure DeviceRGB multiple-source VM fixture.
- [x] Assert Decode affects the final RGB pixels and survives in the immutable image snapshot.
- [x] Assert Interpolate remains true after procedure continuation completes.
- [x] Diagnose the initial focused failure: the fixture inserted nine keys into an eight-entry dictionary and raised `dictfull` before image decoding.
- [x] Increase dictionary capacity to 12 entries.
- [x] Re-run the corrected regression together with Increment 5361 (`vm 3.223s`, exit 0).
- **Status: VERIFIED BY LOCAL TESTS.**
