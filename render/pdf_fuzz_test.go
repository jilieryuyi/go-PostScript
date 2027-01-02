package render

import (
	"context"
	"testing"
)

// These fuzz targets exercise the bounded PDF color-space parsers with
// arbitrary input. The parsers are also used while validating untrusted PDF
// resource dictionaries, so malformed input must return an error rather than
// panic or escape the configured one-megabyte parsing limit.
func FuzzPDFColorSpaceArrayDefinition(f *testing.F) {
	for _, seed := range []string{
		"[/DeviceRGB]",
		"[/Indexed /DeviceRGB 1 <000000FFFFFF>]",
		"[/Separation /Spot /DeviceCMYK 12 0 R]",
		"[]",
		"[/DeviceN [/Cyan /Magenta] /DeviceRGB 12 0 R]",
		"[/DeviceN [/None /None /Cyan] /DeviceRGB 12 0 R]",
		"[/DeviceN [/All /Cyan] /DeviceRGB 12 0 R]",
		"[/DeviceN [/Cyan] /DeviceGray 12 0 R << /Subtype /DeviceN >>]",
		"[/DeviceN [/Cyan] /DeviceGray 12 0 R << /Subtype /DeviceN /Colorants << /Cyan [/Separation /Cyan /DeviceGray 13 0 R] >> >>]",
		"[/DeviceN [/Cyan] /DeviceGray 12 0 R << /Colorants << /SpotOrange [/Separation /SpotOrange /DeviceGray 13 0 R] >> >>]",
		"[/DeviceN [/Cyan] /DeviceGray 12 0 R << >>]",
		"[/DeviceN [/Cyan] /DeviceGray 12 0 R 14 0 R]",
		"[/DeviceN [/Cyan] /DeviceGray 12 0 R << /Colorants 15 0 R >>]",
		"[/DeviceN [/Cyan /Magenta] /DeviceGray 12 0 R << /Subtype /DeviceN /Colorants << /Cyan [/Separation /Cyan /DeviceGray 13 0 R] /Magenta [/Separation /Magenta /DeviceGray 13 0 R] >> >>]",
		"[/Indexed /DeviceRGB 255 <00>]",
		"[/Separation /Spot /DeviceGray 0 0 R]",
	} {
		f.Add([]byte(seed))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 1<<20 {
			t.Skip()
		}
		_, _, _ = parsePDFColorSpaceArrayDefinitionContext(context.Background(), data, 0)
	})
}

func FuzzPDFColorSpaceResourceDefinitions(f *testing.F) {
	for _, seed := range []string{
		"/CS0 /DeviceRGB",
		"/CS0 [/Indexed /DeviceRGB 1 <000000FFFFFF>]",
		"/CS1 [/Separation /Spot /DeviceGray 12 0 R]",
		"/CS0 /DeviceRGB /CS0 /DeviceGray",
		"/CS0 [/DeviceN]",
		"",
	} {
		f.Add([]byte(seed))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 1<<20 {
			t.Skip()
		}
		_, _, _ = parsePDFColorSpaceResourceDefinitionsContext(context.Background(), data)
	})
}


func TestPDFDeviceNColorantsRequireObjectResolver(t *testing.T) {
	input := []byte("[/DeviceN [/Cyan] /DeviceGray 12 0 R << /Subtype /DeviceN /Colorants << /Cyan [/Separation /Cyan /DeviceGray 13 0 R] >> >>]")
	if _, _, err := parsePDFColorSpaceArrayDefinitionContext(context.Background(), input, 0); err != ErrInvalidOptions {
		t.Fatalf("parse DeviceN Colorants without object resolver error = %v; want %v", err, ErrInvalidOptions)
	}
}
