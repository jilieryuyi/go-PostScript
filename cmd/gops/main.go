package main

import (
	"bytes"
	"flag"
	"fmt"
	"image/color"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/jilieryuyi/go-PostScript/document"
	"github.com/jilieryuyi/go-PostScript/render"
)

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "gops:", err)
		os.Exit(1)
	}
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) error {
	flags := flag.NewFlagSet("gops", flag.ContinueOnError)
	flags.SetOutput(stderr)
	output := flags.String("o", "", "output file path")
	formatFlag := flags.String("format", "", "output format: png, jpg, svg, or pdf (default: infer from -o)")
	dpi := flags.Float64("dpi", 72, "raster resolution in dots per inch")
	width := flags.Int("width", 0, "raster output width in pixels")
	height := flags.Int("height", 0, "raster output height in pixels")
	quality := flags.Int("quality", 90, "JPEG quality (1-100)")
	background := flags.String("background", "#ffffff", "JPEG background color (#RRGGBB)")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 1 {
		return fmt.Errorf("usage: gops -o output.{png,jpg,svg,pdf} [options] input.ps|input.eps")
	}
	if *output == "" {
		return fmt.Errorf("-o is required")
	}
	format, err := normalizeFormat(*formatFlag, *output)
	if err != nil {
		return err
	}
	if *dpi <= 0 || *width < 0 || *height < 0 {
		return fmt.Errorf("DPI must be positive and output dimensions cannot be negative")
	}
	if format == "jpg" && (*quality < 1 || *quality > 100) {
		return fmt.Errorf("JPEG quality must be between 1 and 100")
	}
	bg, err := parseBackground(*background)
	if err != nil {
		return err
	}

	var input []byte
	if flags.Arg(0) == "-" {
		input, err = io.ReadAll(stdin)
	} else {
		input, err = os.ReadFile(flags.Arg(0))
	}
	if err != nil {
		return fmt.Errorf("read input: %w", err)
	}
	if document.Detect(input) == document.FormatUnknown {
		return document.ErrUnknownFormat
	}
	options := render.Options{DPI: *dpi, Width: *width, Height: *height}

	if format == "pdf" {
		var encoded bytes.Buffer
		if _, err := render.RenderPDF(input, &encoded, options); err != nil {
			return err
		}
		if err := os.WriteFile(*output, encoded.Bytes(), 0644); err != nil {
			return fmt.Errorf("write output: %w", err)
		}
		return nil
	}

	var pages [][]byte
	switch format {
	case "png":
		pages, _, err = render.RenderPNGPages(input, options)
	case "jpg":
		pages, _, err = render.RenderJPEGPages(input, *quality, bg, options)
	case "svg":
		pages, _, err = render.RenderSVGPages(input, options)
	default:
		return fmt.Errorf("unsupported output format %q", format)
	}
	if err != nil {
		return err
	}
	if len(pages) == 0 {
		return fmt.Errorf("renderer produced no pages")
	}
	for i, page := range pages {
		path := *output
		if len(pages) > 1 {
			path = pageOutputPath(*output, i+1)
		}
		if err := os.WriteFile(path, page, 0644); err != nil {
			return fmt.Errorf("write page %d to %q: %w", i+1, path, err)
		}
	}
	return nil
}

func normalizeFormat(explicit, output string) (string, error) {
	format := strings.ToLower(strings.TrimSpace(explicit))
	if format == "" {
		format = strings.TrimPrefix(strings.ToLower(filepath.Ext(output)), ".")
	}
	if format == "jpeg" {
		format = "jpg"
	}
	switch format {
	case "png", "jpg", "svg", "pdf":
		return format, nil
	default:
		return "", fmt.Errorf("unknown output format %q (choose png, jpg, svg, or pdf)", format)
	}
}

func parseBackground(value string) (color.Color, error) {
	value = strings.TrimPrefix(strings.TrimSpace(value), "#")
	if len(value) != 6 {
		return nil, fmt.Errorf("background must be a six-digit RGB color such as #ffffff")
	}
	var rgb [3]uint8
	for i := range rgb {
		var component uint64
		if _, err := fmt.Sscanf(value[i*2:i*2+2], "%02x", &component); err != nil {
			return nil, fmt.Errorf("invalid background color %q", value)
		}
		rgb[i] = uint8(component)
	}
	return color.RGBA{R: rgb[0], G: rgb[1], B: rgb[2], A: 255}, nil
}

func pageOutputPath(path string, page int) string {
	ext := filepath.Ext(path)
	base := strings.TrimSuffix(path, ext)
	return fmt.Sprintf("%s-%03d%s", base, page, ext)
}
