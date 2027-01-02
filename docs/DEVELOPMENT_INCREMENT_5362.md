## Increment 5362 — split 12-bit planar procedure chunks

- [x] Add three independent DeviceRGB procedure sources for a 2×1, 12-bit ImageType 1 image.
- [x] Split each packed plane into uneven one-byte and two-byte returns, exercising accumulation across chunk boundaries that do not align to samples.
- [x] Assert exact decoded RGB pixels in the painted surface and immutable image-operation snapshot, plus operand-stack cleanup.
- [x] Run the focused split-chunk and asymmetric-EOF regressions (`vm 2.022s`, exit 0).
- **Status: VERIFIED BY LOCAL TESTS.**
