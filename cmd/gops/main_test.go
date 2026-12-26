package main

import (
	"image/color"
	"testing"
)

func TestNormalizeFormat(t *testing.T) {
	tests := []struct {
		name, explicit, output, want string
		wantErr bool
	}{
		{name: "infer png", output: "out.png", want: "png"},
		{name: "infer jpeg alias", output: "out.JPEG", want: "jpg"},
		{name: "explicit overrides extension", explicit: "svg", output: "out.pdf", want: "svg"},
		{name: "trim and lowercase", explicit: " JPG ", output: "out.bin", want: "jpg"},
		{name: "unsupported", explicit: "tiff", output: "out.tiff", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := normalizeFormat(tt.explicit, tt.output)
			if (err != nil) != tt.wantErr {
				t.Fatalf("normalizeFormat() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Fatalf("normalizeFormat() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestParseBackground(t *testing.T) {
	got, err := parseBackground("#12a0ff")
	if err != nil {
		t.Fatal(err)
	}
	want := color.RGBA{R: 0x12, G: 0xa0, B: 0xff, A: 0xff}
	if got != want {
		t.Fatalf("parseBackground() = %#v, want %#v", got, want)
	}
	for _, value := range []string{"", "#fff", "#gg0000", "1234567"} {
		if _, err := parseBackground(value); err == nil {
			t.Errorf("parseBackground(%q) succeeded, want error", value)
		}
	}
}

func TestPageOutputPath(t *testing.T) {
	if got, want := pageOutputPath("artwork.png", 2), "artwork-002.png"; got != want {
		t.Fatalf("pageOutputPath() = %q, want %q", got, want)
	}
	if got, want := pageOutputPath("dir.with.dot/artwork", 12), "dir.with.dot/artwork-012"; got != want {
		t.Fatalf("pageOutputPath() = %q, want %q", got, want)
	}
}
