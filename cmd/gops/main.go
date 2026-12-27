package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"image/color"
	"io"
	"os"
	"path/filepath"
	"strconv"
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
	pageSelection := flags.String("pages", "", "pages to render (for example 1,3-5; default: all)")
	maxInputBytes := flags.Int64("max-input-bytes", 0, "maximum input size in bytes (0: unlimited)")
	maxPixels := flags.Int64("max-pixels", 0, "maximum output raster pixels (0: use renderer default)")
	maxPages := flags.Int("max-pages", 0, "maximum pages to convert (0: unlimited)")
	maxOutputBytes := flags.Int64("max-output-bytes", 0, "maximum cumulative encoded output size in bytes (0: unlimited)")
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
	if *maxInputBytes < 0 || *maxPixels < 0 || *maxPages < 0 || *maxOutputBytes < 0 {
		return fmt.Errorf("maximum input size, pixel limit, page limit, and output byte limit cannot be negative")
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
		input, err = readInput(stdin, *maxInputBytes)
	} else {
		var file *os.File
		file, err = os.Open(flags.Arg(0))
		if err == nil {
			input, err = readInput(file, *maxInputBytes)
			closeErr := file.Close()
			if err == nil {
				err = closeErr
			}
		}
	}
	if err != nil {
		return fmt.Errorf("read input: %w", err)
	}
	if document.Detect(input) == document.FormatUnknown {
		return document.ErrUnknownFormat
	}
	options := render.Options{DPI: *dpi, Width: *width, Height: *height, MaxInputBytes: *maxInputBytes, MaxPixels: *maxPixels, MaxPages: *maxPages, MaxOutputBytes: *maxOutputBytes}

	if format == "pdf" {
		var encoded bytes.Buffer
		if _, err := render.RenderPDFPageSelection(input, &encoded, options, *pageSelection); err != nil { return err }
		return writeOutputs([]string{*output}, [][]byte{encoded.Bytes()})
	}

	var pages [][]byte
	switch format {
	case "png":
		pages, _, err = render.RenderPNGPageSelection(input, options, *pageSelection)
	case "jpg":
		pages, _, err = render.RenderJPEGPageSelection(input, *quality, bg, options, *pageSelection)
	case "svg":
		pages, _, err = render.RenderSVGPageSelection(input, options, *pageSelection)
	default:
		return fmt.Errorf("unsupported output format %q", format)
	}
	if err != nil {
		return err
	}
	if len(pages) == 0 { return fmt.Errorf("renderer produced no pages") }
	pageNumbers, err := selectedPageNumbers(*pageSelection, len(pages), 0)
	if err != nil { return err }
	outputs := make([][]byte, 0, len(pages))
	paths := make([]string, 0, len(pages))
	for index, page := range pages {
		outputs = append(outputs, page)
		path := *output
		if len(pages) > 1 { path = pageOutputPath(*output, pageNumbers[index]) }
		paths = append(paths, path)
	}
	return writeOutputs(paths, outputs)
}


// readInput buffers a command-line input while enforcing an optional byte cap.
// A one-byte probe distinguishes an exactly-at-limit input from a truncated
// document without allowing the buffer to grow beyond the configured limit.
func readInput(reader io.Reader, maxBytes int64) ([]byte, error) {
	if reader == nil || maxBytes < 0 {
		return nil, fmt.Errorf("invalid input reader or byte limit")
	}
	if maxBytes == 0 {
		return io.ReadAll(reader)
	}
	data, err := io.ReadAll(io.LimitReader(reader, maxBytes))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) < maxBytes {
		return data, nil
	}
	var probe [1]byte
	n, probeErr := io.ReadFull(reader, probe[:])
	if n > 0 {
		return nil, fmt.Errorf("input exceeds -max-input-bytes limit (%d bytes)", maxBytes)
	}
	if probeErr != nil && !errors.Is(probeErr, io.EOF) && !errors.Is(probeErr, io.ErrUnexpectedEOF) {
		return nil, probeErr
	}
	return data, nil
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
		component, err := strconv.ParseUint(value[i*2:i*2+2], 16, 8)
		if err != nil {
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

// selectedPageNumbers parses one-based selectors such as "1,3-5". The
// selection renderer has already validated the requested upper bound before
// this helper is called, so this only reconstructs original page numbers for
// deterministic output filenames.
func selectedPageNumbers(spec string, renderedPages, maxPage int) ([]int, error) {
	spec = strings.TrimSpace(spec)
	if spec == "" {
		pages := make([]int, renderedPages)
		for index := range pages { pages[index] = index + 1 }
		return pages, nil
	}
	seen := make(map[int]bool)
	var pages []int
	for _, item := range strings.Split(spec, ",") {
		item = strings.TrimSpace(item)
		if item == "" { return nil, fmt.Errorf("invalid empty page selector in %q", spec) }
		parts := strings.Split(item, "-")
		if len(parts) > 2 { return nil, fmt.Errorf("invalid page range %q", item) }
		start, err := strconv.Atoi(strings.TrimSpace(parts[0]))
		if err != nil || start < 1 { return nil, fmt.Errorf("invalid page number %q", parts[0]) }
		end := start
		if len(parts) == 2 { end, err = strconv.Atoi(strings.TrimSpace(parts[1])); if err != nil || end < start { return nil, fmt.Errorf("invalid page range %q", item) } }
		if maxPage > 0 && end > maxPage { return nil, fmt.Errorf("page selection %q exceeds document page count %d", item, maxPage) }
		for page := start; page <= end; page++ {
			if seen[page] { return nil, fmt.Errorf("page %d is selected more than once", page) }
			seen[page] = true
			pages = append(pages, page)
		}
	}
	if renderedPages >= 0 && len(pages) != renderedPages {
		return nil, fmt.Errorf("page selection resolved to %d pages, renderer returned %d", len(pages), renderedPages)
	}
	return pages, nil
}

// selectPageIndices parses one-based selectors such as "1,3-5".
func selectPageIndices(spec string, total int) ([]int, error) {
	if total < 1 { return nil, fmt.Errorf("document has no pages") }
	if strings.TrimSpace(spec) == "" {
		out := make([]int, total)
		for i := range out { out[i] = i }
		return out, nil
	}
	pages, err := selectedPageNumbers(spec, -1, total)
	if err != nil { return nil, err }
	out := make([]int, len(pages))
	for index, page := range pages {
		if page > total { return nil, fmt.Errorf("page selection %q exceeds document page count %d", spec, total) }
		out[index] = page - 1
	}
	return out, nil
}

// writeOutputs stages all payloads before replacing destinations and restores
// pre-existing files if any installation rename fails.
func writeOutputs(paths []string, contents [][]byte) error {
	if len(paths) == 0 || len(paths) != len(contents) { return fmt.Errorf("output path/content count mismatch") }
	type staged struct { path, temp, backup string; hadOriginal, installed bool }
	files := make([]staged, len(paths))
	defer func() { for _, file := range files { if file.temp != "" { _ = os.Remove(file.temp) }; if file.backup != "" && !file.hadOriginal { _ = os.Remove(file.backup) } } }()
	seen := make(map[string]bool, len(paths))
	for i, path := range paths {
		clean := filepath.Clean(path); if path == "" || seen[clean] { return fmt.Errorf("empty or duplicate output path %q", path) }; seen[clean] = true
		file, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".stage-*"); if err != nil { return fmt.Errorf("stage output %q: %w", path, err) }
		files[i].path, files[i].temp = path, file.Name()
		if _, err := file.Write(contents[i]); err != nil { _ = file.Close(); return fmt.Errorf("stage output %q: %w", path, err) }
		if err := file.Sync(); err != nil { _ = file.Close(); return fmt.Errorf("sync staged output %q: %w", path, err) }
		if err := file.Close(); err != nil { return fmt.Errorf("close staged output %q: %w", path, err) }
	}
	restore := func() error {
		var restoreErr error
		for i := len(files)-1; i >= 0; i-- { if files[i].hadOriginal { if err := os.Rename(files[i].backup, files[i].path); err != nil { restoreErr = errors.Join(restoreErr, fmt.Errorf("restore %q from %q: %w", files[i].path, files[i].backup, err)) } else { files[i].backup = ""; files[i].hadOriginal = false } } }
		return restoreErr
	}
	for i := range files {
		placeholder, err := os.CreateTemp(filepath.Dir(files[i].path), "."+filepath.Base(files[i].path)+".backup-*"); if err != nil { return errors.Join(fmt.Errorf("prepare backup for %q: %w", files[i].path, err), restore()) }
		files[i].backup = placeholder.Name(); if err := placeholder.Close(); err != nil { return errors.Join(fmt.Errorf("close backup placeholder: %w", err), restore()) }
		if err := os.Remove(files[i].backup); err != nil { return errors.Join(fmt.Errorf("remove backup placeholder: %w", err), restore()) }
		if err := os.Rename(files[i].path, files[i].backup); err == nil { files[i].hadOriginal = true } else if os.IsNotExist(err) { files[i].backup = "" } else { files[i].backup = ""; return errors.Join(fmt.Errorf("preserve existing output %q: %w", files[i].path, err), restore()) }
	}
	rollback := func() error {
		var rollbackErr error
		for i := len(files)-1; i >= 0; i-- { if files[i].installed { if err := os.Remove(files[i].path); err != nil && !os.IsNotExist(err) { rollbackErr = errors.Join(rollbackErr, fmt.Errorf("remove partial output %q: %w", files[i].path, err)) } } }
		return errors.Join(rollbackErr, restore())
	}
	for i := range files { if err := os.Rename(files[i].temp, files[i].path); err != nil { return errors.Join(fmt.Errorf("install output %q: %w", files[i].path, err), rollback()) }; files[i].temp = ""; files[i].installed = true }
	for i := range files { if files[i].hadOriginal { _ = os.Remove(files[i].backup); files[i].backup = ""; files[i].hadOriginal = false } }
	return nil
}
