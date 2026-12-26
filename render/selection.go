package render

import (
	"fmt"
	"image/color"
	"strconv"
	"strings"

	"github.com/jilieryuyi/go-PostScript/document"
)

// selectPageIndices parses a one-based page selection such as "2", "1-3",
// or "1,3-4". An empty selection means all pages. Duplicate and out-of-range
// page numbers are rejected rather than silently normalized.
func selectPageIndices(spec string, total int) ([]int, error) {
	if total < 1 {
		return nil, fmt.Errorf("render: document has no pages")
	}
	spec = strings.TrimSpace(spec)
	if spec == "" {
		indices := make([]int, total)
		for i := range indices {
			indices[i] = i
		}
		return indices, nil
	}
	seen := make(map[int]bool)
	var indices []int
	for _, item := range strings.Split(spec, ",") {
		item = strings.TrimSpace(item)
		if item == "" {
			return nil, fmt.Errorf("render: invalid empty page selector in %q", spec)
		}
		parts := strings.Split(item, "-")
		if len(parts) > 2 {
			return nil, fmt.Errorf("render: invalid page range %q", item)
		}
		start, err := strconv.Atoi(strings.TrimSpace(parts[0]))
		if err != nil || start < 1 {
			return nil, fmt.Errorf("render: invalid page number %q", parts[0])
		}
		end := start
		if len(parts) == 2 {
			end, err = strconv.Atoi(strings.TrimSpace(parts[1]))
			if err != nil || end < start {
				return nil, fmt.Errorf("render: invalid page range %q", item)
			}
		}
		if end > total {
			return nil, fmt.Errorf("render: page selection %q exceeds document page count %d", item, total)
		}
		for page := start; page <= end; page++ {
			if seen[page] {
				return nil, fmt.Errorf("render: page %d is selected more than once", page)
			}
			seen[page] = true
			indices = append(indices, page-1)
		}
	}
	return indices, nil
}

// RenderPNGPageSelection renders and encodes only the selected one-based pages.
// The selection syntax is shared with RenderPDFPageSelection.
func RenderPNGPageSelection(data []byte, options Options, selection string) ([][]byte, document.Info, error) {
	pages, info, err := RenderPNGPages(data, options)
	if err != nil {
		return nil, info, err
	}
	indices, err := selectPageIndices(selection, len(pages))
	if err != nil {
		return nil, info, err
	}
	selected := make([][]byte, 0, len(indices))
	for _, index := range indices {
		selected = append(selected, pages[index])
	}
	info.Pages = len(selected)
	return selected, info, nil
}

// RenderJPEGPageSelection renders and encodes only the selected one-based pages.
// A nil background selects opaque white for transparent source pixels.
func RenderJPEGPageSelection(data []byte, quality int, background color.Color, options Options, selection string) ([][]byte, document.Info, error) {
	pages, info, err := RenderJPEGPages(data, quality, background, options)
	if err != nil {
		return nil, info, err
	}
	indices, err := selectPageIndices(selection, len(pages))
	if err != nil {
		return nil, info, err
	}
	selected := make([][]byte, 0, len(indices))
	for _, index := range indices {
		selected = append(selected, pages[index])
	}
	info.Pages = len(selected)
	return selected, info, nil
}

// RenderSVGPageSelection renders only the selected one-based pages.
// The selection syntax is shared with RenderPDFPageSelection.
func RenderSVGPageSelection(data []byte, options Options, selection string) ([][]byte, document.Info, error) {
	pages, info, err := RenderSVGPages(data, options)
	if err != nil {
		return nil, info, err
	}
	indices, err := selectPageIndices(selection, len(pages))
	if err != nil {
		return nil, info, err
	}
	selected := make([][]byte, 0, len(indices))
	for _, index := range indices {
		selected = append(selected, pages[index])
	}
	info.Pages = len(selected)
	return selected, info, nil
}
