## Increment 5363 — asymmetric 12-bit planar EOF row truncation

- [x] Add three independent 12-bit DeviceRGB procedure planes for a two-row image.
- [x] Make the middle plane return one complete row plus one stray byte before EOF, while the other planes deliver all rows.
- [x] Assert that only the common complete row is painted and that the original image height remains represented with a transparent second row in the operation snapshot.
- [x] Run the focused split-chunk and asymmetric-EOF regressions (`vm 2.022s`, exit 0).
- **Status: VERIFIED BY LOCAL TESTS.**
