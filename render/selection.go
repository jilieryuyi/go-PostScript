package render

import (
	"bytes"
	"fmt"
	"image/color"
	"sort"
	"strconv"
	"strings"

	"github.com/jilieryuyi/go-PostScript/document"
	"github.com/jilieryuyi/go-PostScript/raster"
)

type pageRange struct{ first, last int }

type pageSelection struct {
	all          bool
	ranges       []pageRange
	sortedRanges []pageRange
	max          int
}

func parsePageSelection(spec string) (pageSelection, error) {
	spec = strings.TrimSpace(spec)
	if spec == "" { return pageSelection{all:true}, nil }
	parsed := pageSelection{}
	for _, item := range strings.Split(spec, ",") {
		item = strings.TrimSpace(item)
		if item == "" { return pageSelection{}, fmt.Errorf("render: invalid empty page selector in %q", spec) }
		parts := strings.Split(item, "-")
		if len(parts)>2 { return pageSelection{}, fmt.Errorf("render: invalid page range %q",item) }
		first,err:=strconv.Atoi(strings.TrimSpace(parts[0]))
		if err!=nil||first<1 { return pageSelection{},fmt.Errorf("render: invalid page number %q",parts[0]) }
		last:=first
		if len(parts)==2 {
			last,err=strconv.Atoi(strings.TrimSpace(parts[1]))
			if err!=nil||last<first { return pageSelection{},fmt.Errorf("render: invalid page range %q",item) }
		}
		parsed.ranges=append(parsed.ranges,pageRange{first:first,last:last})
		if last>parsed.max { parsed.max=last }
	}
	// Keep caller order for output, but validate overlap against a sorted copy.
	// This avoids quadratic pairwise scans for selectors with many ranges.
	ordered := append([]pageRange(nil), parsed.ranges...)
	sort.Slice(ordered, func(i, j int) bool {
		if ordered[i].first == ordered[j].first {
			return ordered[i].last < ordered[j].last
		}
		return ordered[i].first < ordered[j].first
	})
	maxLast := ordered[0].last
	for index := 1; index < len(ordered); index++ {
		if ordered[index].first <= maxLast {
			return pageSelection{}, fmt.Errorf("render: page selection %q contains duplicate pages", spec)
		}
		if ordered[index].last > maxLast {
			maxLast = ordered[index].last
		}
	}
	parsed.sortedRanges = ordered
	return parsed,nil
}

// contains uses a separately sorted range index so page delivery remains O(log n)
// even when the caller supplies many disjoint ranges in an arbitrary order.
func (s pageSelection) contains(index int) bool {
	// Page indexes are zero-based and non-negative. MaxInt cannot be
	// converted to a one-based page number without overflowing.
	if index < 0 || index == int(^uint(0)>>1) {
		return false
	}
	if s.all {
		return true
	}
	page := index + 1
	position := sort.Search(len(s.sortedRanges), func(i int) bool {
		return s.sortedRanges[i].last >= page
	})
	return position < len(s.sortedRanges) && s.sortedRanges[position].first <= page
}

func (s pageSelection) validate(total int) error {
	if total<1 { return fmt.Errorf("render: document has no pages") }
	if !s.all && s.max>total { return fmt.Errorf("render: page selection exceeds document page count %d",total) }
	return nil
}

func (s pageSelection) indices(total int) []int {
	capacity := total
	if !s.all {
		capacity = 0
		for _, r := range s.ranges {
			capacity += r.last - r.first + 1
		}
	}
	indices := make([]int, 0, capacity)
	if s.all {
		for i := 0; i < total; i++ {
			indices = append(indices, i)
		}
		return indices
	}
	for _, r := range s.ranges {
		// Break before incrementing the final page: when last is MaxInt,
		// page++ would wrap to a negative value and keep the loop running.
		for page := r.first; ; page++ {
			indices = append(indices, page-1)
			if page == r.last {
				break
			}
		}
	}
	return indices
}

func selectPageIndices(spec string,total int)([]int,error){
	selection,err:=parsePageSelection(spec);if err!=nil{return nil,err}
	if err:=selection.validate(total);err!=nil{return nil,err}
	return selection.indices(total),nil
}

// orderedEncodedPageResults restores caller range order without allocating a
// second page-index slice. The all-pages case uses ascending source-page order.
func orderedEncodedPageResults(selection pageSelection, encoded map[int][]byte) [][]byte {
	pages := make([][]byte, 0, len(encoded))
	if selection.all {
		indices := make([]int, 0, len(encoded))
		for index := range encoded {
			indices = append(indices, index)
		}
		sort.Ints(indices)
		for _, index := range indices {
			pages = append(pages, encoded[index])
		}
		return pages
	}
	for _, selectedRange := range selection.ranges {
		for page := selectedRange.first; ; page++ {
			if encodedPage, ok := encoded[page-1]; ok {
				pages = append(pages, encodedPage)
			}
			if page == selectedRange.last {
				break
			}
		}
	}
	return pages
}

// RenderPNGPageSelection renders and encodes only selected pages. Unselected
// page snapshots and PNG encodings are skipped.
func RenderPNGPageSelection(data []byte, options Options, spec string) ([][]byte, document.Info, error) {
	selection, err := parsePageSelection(spec)
	if err != nil {
		return nil, document.Info{}, err
	}
	encoded := make(map[int][]byte)
	var outputBytes int64
	info, err := renderPagesSelectedWithCallback(data, options, selection, func(pageIndex int, surface *raster.Surface) error {
		var output bytes.Buffer
		if err := surface.EncodePNG(&output); err != nil {
			return fmt.Errorf("render: encode PNG page %d: %w", pageIndex+1, err)
		}
		if err := checkOutputBudget(options, &outputBytes, output.Len()); err != nil { return err }
		encoded[pageIndex] = output.Bytes()
		return nil
	})
	if err != nil {
		return nil, info, err
	}
	return orderedEncodedPageResults(selection, encoded), info, nil
}

// RenderJPEGPageSelection renders and encodes only selected pages. A nil
// background selects opaque white for transparent source pixels.
func RenderJPEGPageSelection(data []byte, quality int, background color.Color, options Options, spec string) ([][]byte, document.Info, error) {
	if quality < 1 || quality > 100 {
		return nil, document.Info{}, raster.ErrInvalidJPEGQuality
	}
	if background == nil {
		background = color.White
	}
	selection, err := parsePageSelection(spec)
	if err != nil {
		return nil, document.Info{}, err
	}
	encoded := make(map[int][]byte)
	var outputBytes int64
	info, err := renderPagesSelectedWithCallback(data, options, selection, func(pageIndex int, surface *raster.Surface) error {
		var output bytes.Buffer
		if err := surface.EncodeJPEG(&output, quality, background); err != nil {
			return fmt.Errorf("render: encode JPEG page %d: %w", pageIndex+1, err)
		}
		if err := checkOutputBudget(options, &outputBytes, output.Len()); err != nil { return err }
		encoded[pageIndex] = output.Bytes()
		return nil
	})
	if err != nil {
		return nil, info, err
	}
	return orderedEncodedPageResults(selection, encoded), info, nil
}

// RenderSVGPageSelection serializes only selected pages; paint events from
// unselected pages are discarded at each showpage boundary.
func RenderSVGPageSelection(data []byte, options Options, selection string) ([][]byte, document.Info, error) {
	return renderSVGPagesSelected(data,options,selection)
}


// renderEncodedPageSelectionEach encodes one selected page at a time and
// invokes deliver before the interpreter advances to the next page. The
// encoded byte slice is owned by the callback invocation; callers that retain
// it should copy it. Returning from the callback releases the renderer's
// reference, bounding transient encoded output memory to one page.
func renderEncodedPageSelectionEach(data []byte, options Options, selection pageSelection, encode func(*raster.Surface) ([]byte, error), deliver func(int, []byte) error) (document.Info, error) {
	if deliver == nil {
		return document.Info{}, fmt.Errorf("render: nil page delivery callback")
	}
	var outputBytes int64
	return renderPagesSelectedWithCallback(data, options, selection, func(pageIndex int, surface *raster.Surface) error {
		encoded, err := encode(surface)
		if err != nil {
			return fmt.Errorf("render: encode page %d: %w", pageIndex+1, err)
		}
		if err := checkOutputBudget(options, &outputBytes, len(encoded)); err != nil { return err }
		if err := renderContextError(options); err != nil {
			return err
		}
		if err := deliver(pageIndex, encoded); err != nil {
			return fmt.Errorf("render: deliver page %d: %w", pageIndex+1, err)
		}
		return nil
	})
}

// RenderPNGPageSelectionEach renders selected pages and delivers each encoded
// PNG to deliver immediately, in document order. The callback receives a
// zero-based page index and a page-local PNG byte slice. The renderer does not
// retain encoded results after the callback returns; copy the bytes if they
// must outlive the callback. Returning an error stops document execution.
func RenderPNGPageSelectionEach(data []byte, options Options, spec string, deliver func(pageIndex int, encoded []byte) error) (document.Info, error) {
	selection, err := parsePageSelection(spec)
	if err != nil {
		return document.Info{}, err
	}
	return renderEncodedPageSelectionEach(data, options, selection, func(surface *raster.Surface) ([]byte, error) {
		var output bytes.Buffer
		if err := surface.EncodePNG(&output); err != nil {
			return nil, err
		}
		return output.Bytes(), nil
	}, deliver)
}

// RenderPNGPagesEach is the streaming-callback equivalent of RenderPNGPages.
// Pages are delivered in document order, one encoded PNG at a time.
func RenderPNGPagesEach(data []byte, options Options, deliver func(pageIndex int, encoded []byte) error) (document.Info, error) {
	return RenderPNGPageSelectionEach(data, options, "", deliver)
}

// RenderJPEGPageSelectionEach renders selected pages and delivers each
// encoded JPEG immediately, in document order. A nil background selects
// opaque white. The callback receives a zero-based page index and a page-local
// byte slice; copy it if it must outlive the callback. Returning an error stops
// document execution.
func RenderJPEGPageSelectionEach(data []byte, quality int, background color.Color, options Options, spec string, deliver func(pageIndex int, encoded []byte) error) (document.Info, error) {
	if quality < 1 || quality > 100 {
		return document.Info{}, raster.ErrInvalidJPEGQuality
	}
	if background == nil {
		background = color.White
	}
	selection, err := parsePageSelection(spec)
	if err != nil {
		return document.Info{}, err
	}
	return renderEncodedPageSelectionEach(data, options, selection, func(surface *raster.Surface) ([]byte, error) {
		var output bytes.Buffer
		if err := surface.EncodeJPEG(&output, quality, background); err != nil {
			return nil, err
		}
		return output.Bytes(), nil
	}, deliver)
}

// RenderJPEGPagesEach is the streaming-callback equivalent of RenderJPEGPages.
// Pages are delivered in document order, one encoded JPEG at a time.
func RenderJPEGPagesEach(data []byte, quality int, background color.Color, options Options, deliver func(pageIndex int, encoded []byte) error) (document.Info, error) {
	return RenderJPEGPageSelectionEach(data, quality, background, options, "", deliver)
}
