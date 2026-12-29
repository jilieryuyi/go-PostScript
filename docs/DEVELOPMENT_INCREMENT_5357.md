## Increment 5357 — reject malformed ImageType 1 component sources

- [x] Add VM table-driven tests for a non-array DataSource, too few/many component sources, an invalid component type, unsupported DeviceGray, and a non-boolean MultipleDataSources value.
- [x] Assert the expected PostScript error and that invalid input records no image operation.
- [x] Run the focused VM regression successfully (`vm 2.769s`, exit 0).
- **Status: REGRESSION ADDED / VERIFIED.**
