# Increment 5939 — resolve named planar image data sources

## Change

- Resolve executable names stored in the three-element `/DataSource` array for DeviceRGB `/MultipleDataSources true` image dictionaries.
- Perform lookup through the active dictionary stack before validating component source types, and retain the resolved object in the component-source snapshot consumed by the existing string/file/procedure readers.
- Return an explicit `undefined` error for missing source names and preserve dictionary lookup failures as diagnostic causes.
- Reuse the existing mixed file/procedure/string regression, which verifies decoded RGB pixels, operand-stack cleanup, caller-owned file lifetime, and exact file read position.

## Validation

- **Implementation committed; local validation pending.** The connected GitHub editing environment cannot execute Go tests or formatters.
- Focused command:

```sh
go test ./vm -run '^TestImageDictionaryMultipleDataSourcesMixesFileAndProcedurePlanes$' -count=1
```

