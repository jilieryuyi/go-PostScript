## Increment 5361 — independent procedure-backed component planes

- [x] Add an ImageType 1 DeviceRGB regression with all three component sources supplied by separate procedures.
- [x] Make each procedure return two one-byte chunks for a two-row image, exercising independent continuation and row assembly for every plane.
- [x] Assert exact RGB pixels in both the painted surface and immutable image-operation snapshot, and verify operand-stack cleanup.
- [ ] Run the focused VM regressions for Increments 5360 and 5361 on this exact revision.
- **Status: REGRESSIONS ADDED / LOCAL VALIDATION PENDING.**
