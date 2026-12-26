// Package document detects PostScript document containers and reads DSC metadata.
package document

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/jilieryuyi/go-PostScript/object"
	"github.com/jilieryuyi/go-PostScript/parser"
)

type Format uint8

const (
	FormatUnknown Format = iota
	FormatPostScript
	FormatEPS
)

func (f Format) String() string {
	switch f {
	case FormatPostScript:
		return "PostScript"
	case FormatEPS:
		return "EPS"
	default:
		return "unknown"
	}
}

var (
	ErrInvalidRasterOptions = errors.New("document: invalid raster dimensions or resolution")
	ErrMissingPageBounds = errors.New("document: page bounds are required to infer raster dimensions")
	ErrUnknownFormat = errors.New("document: unknown input format")
	ErrInvalidEPSHeader = errors.New("document: invalid DOS EPS header")
	ErrInvalidDSC = errors.New("document: invalid DSC metadata")
)

const (
	dosEPSMagic = uint32(0xC6D3D0C5)
	dosEPSHeaderSize = 30
	maxDSCLine = 1024 * 1024
	maxDSCEmbeddedDepth = 256
	// maxDSCPages bounds metadata allocations for adversarial documents.
	maxDSCPages = 100000
)

// Box is a page rectangle in PostScript points, with an origin at the
// lower-left corner. Coordinates are not rounded to integer points.
type Box struct {
	LLX float64
	LLY float64
	URX float64
	URY float64
}

func (b Box) Width() float64  { return b.URX - b.LLX }
func (b Box) Height() float64 { return b.URY - b.LLY }

// Page describes DSC metadata associated with one %%Page section.
// Page-local bounds are optional; callers should fall back to document bounds
// when neither page box is present.
type Page struct {
	Label string
	Ordinal int
	BoundingBox *Box
	HiResBoundingBox *Box
}

// Info contains the input classification and the DSC fields needed to set up
// a page before interpreting its PostScript program.
// Bounds returns the most precise available page-local bounds.
func (p Page) Bounds() (Box, bool) {
	if p.HiResBoundingBox != nil {
		return *p.HiResBoundingBox, true
	}
	if p.BoundingBox != nil {
		return *p.BoundingBox, true
	}
	return Box{}, false
}

type Info struct {
	Format Format
	BoundingBox *Box
	HiResBoundingBox *Box
	PageDetails []Page
	Pages int
	PageOrder string
	Title string
	Creator string
	LanguageLevel int
	PSOffset uint32
	PSLength uint32
}

// Detect classifies an ASCII PostScript or EPS source, or a DOS EPS container.
// It does not validate the complete document.
func Detect(data []byte) Format {
	if len(data) >= 4 && binary.LittleEndian.Uint32(data[:4]) == dosEPSMagic {
		return FormatEPS
	}
	if !bytes.HasPrefix(data, []byte("%!PS")) {
		return FormatUnknown
	}
	firstLine := data
	if i := bytes.IndexByte(firstLine, '\n'); i >= 0 {
		firstLine = firstLine[:i]
	}
	if bytes.Contains(firstLine, []byte("EPSF-")) {
		return FormatEPS
	}
	return FormatPostScript
}

// ExtractPostScript returns the executable PostScript section of an ASCII
// PS/EPS document or DOS EPS container. The returned slice aliases data.
func ExtractPostScript(data []byte) ([]byte, error) {
	if len(data) >= 4 && binary.LittleEndian.Uint32(data[:4]) == dosEPSMagic {
		if len(data) < dosEPSHeaderSize {
			return nil, ErrInvalidEPSHeader
		}
		// DOS EPS checksums XOR the fourteen big-endian 16-bit words
		// spanning bytes 0..27. The checksum word is big-endian too;
		// 0xFFFF is the format-defined sentinel meaning "ignore".
		checksum := binary.BigEndian.Uint16(data[28:30])
		if checksum != 0xFFFF {
			var want uint16
			for i := 0; i < 28; i += 2 {
				want ^= binary.BigEndian.Uint16(data[i : i+2])
			}
			if checksum != want {
				return nil, ErrInvalidEPSHeader
			}
		}
		sections := []struct {
			name string
			offset uint32
			length uint32
		}{
			{"PostScript", binary.LittleEndian.Uint32(data[4:8]), binary.LittleEndian.Uint32(data[8:12])},
			{"WMF preview", binary.LittleEndian.Uint32(data[12:16]), binary.LittleEndian.Uint32(data[16:20])},
			{"TIFF preview", binary.LittleEndian.Uint32(data[20:24]), binary.LittleEndian.Uint32(data[24:28])},
		}
		type byteRange struct { start, end uint64; name string }
		ranges := make([]byteRange, 0, len(sections))
		for _, section := range sections {
			if section.offset == 0 && section.length == 0 {
				if section.name == "PostScript" { return nil, ErrInvalidEPSHeader }
				continue
			}
			end := uint64(section.offset) + uint64(section.length)
			if section.offset < dosEPSHeaderSize || section.length == 0 || end > uint64(len(data)) {
				return nil, ErrInvalidEPSHeader
			}
			current := byteRange{start:uint64(section.offset), end:end, name:section.name}
			for _, previous := range ranges {
				if current.start < previous.end && previous.start < current.end {
					return nil, ErrInvalidEPSHeader
				}
			}
			ranges = append(ranges, current)
		}
		offset := sections[0].offset
		length := sections[0].length
		// Recompute the PostScript end from its validated range. The per-section
		// loop's end variable is intentionally scoped to each iteration.
		end := uint64(offset) + uint64(length)
		source := data[int(offset):int(end)]
		if !bytes.HasPrefix(source, []byte("%!PS")) {
			return nil, ErrInvalidEPSHeader
		}
		return source, nil
	}
	if !bytes.HasPrefix(data, []byte("%!PS")) {
		return nil, ErrUnknownFormat
	}
	return data, nil
}

// Parse reads DSC metadata without executing the PostScript program. For DOS
// EPS input, DSC parsing is restricted to the embedded PostScript section.
func Parse(data []byte) (Info, error) {
	var info Info
	info.Format = Detect(data)
	if info.Format == FormatUnknown {
		return info, ErrUnknownFormat
	}
	source, err := ExtractPostScript(data)
	if err != nil {
		return info, err
	}
	if info.Format == FormatEPS && len(data) >= 4 && binary.LittleEndian.Uint32(data[:4]) == dosEPSMagic {
		info.PSOffset = binary.LittleEndian.Uint32(data[4:8])
		info.PSLength = binary.LittleEndian.Uint32(data[8:12])
	}
	if err := parseDSC(source, &info); err != nil {
		return info, err
	}
	return info, nil
}

// LoadProgram extracts, parses, and converts a PS/EPS document into the
// object model consumed by the VM. DSC metadata is returned alongside the
// program so callers can configure page geometry before execution.
func LoadProgram(data []byte) (Info, *object.Program, error) {
	info, err := Parse(data)
	if err != nil {
		return info, nil, err
	}
	source, err := ExtractPostScript(data)
	if err != nil {
		return info, nil, err
	}
	syntax, err := parser.ParseSource(source)
	if err != nil {
		return info, nil, fmt.Errorf("document: parse PostScript source: %w", err)
	}
	program, err := object.Convert(syntax)
	if err != nil {
		return info, nil, fmt.Errorf("document: convert PostScript objects: %w", err)
	}
	return info, program, nil
}

// RasterDimensions calculates output pixels from page bounds and resolution.
// A zero DPI selects 72 DPI. Supplying both width and height uses those exact
// dimensions; supplying only one preserves the page aspect ratio.
func (i Info) RasterDimensions(dpi float64, width, height int) (RasterSize, error) {
	if math.IsNaN(dpi) || math.IsInf(dpi, 0) || dpi < 0 || width < 0 || height < 0 {
		return RasterSize{}, ErrInvalidRasterOptions
	}
	if dpi == 0 {
		dpi = 72
	}
	if width > 0 && height > 0 {
		return RasterSize{Width: width, Height: height}, nil
	}
	bounds, ok := i.PageBounds()
	if !ok {
		return RasterSize{}, ErrMissingPageBounds
	}
	pageWidth, pageHeight := bounds.Width(), bounds.Height()
	if math.IsNaN(pageWidth) || math.IsInf(pageWidth, 0) || math.IsNaN(pageHeight) || math.IsInf(pageHeight, 0) || pageWidth <= 0 || pageHeight <= 0 {
		return RasterSize{}, ErrInvalidRasterOptions
	}
	if width == 0 && height == 0 {
		var err error
		width, err = pixelsFromPoints(pageWidth, dpi)
		if err != nil { return RasterSize{}, err }
		height, err = pixelsFromPoints(pageHeight, dpi)
		if err != nil { return RasterSize{}, err }
	} else if width > 0 {
		var err error
		height, err = scaledDimension(float64(width)*pageHeight/pageWidth)
		if err != nil { return RasterSize{}, err }
	} else {
		var err error
		width, err = scaledDimension(float64(height)*pageWidth/pageHeight)
		if err != nil { return RasterSize{}, err }
	}
	return RasterSize{Width: width, Height: height}, nil
}

func pixelsFromPoints(points, dpi float64) (int, error) {
	return scaledDimension(points * dpi / 72)
}

func scaledDimension(value float64) (int, error) {
	maxInt := int(^uint(0) >> 1)
	if math.IsNaN(value) || math.IsInf(value, 0) || value <= 0 || value >= float64(maxInt) {
		return 0, ErrInvalidRasterOptions
	}
	return int(math.Ceil(value)), nil
}

// PageBoundsAt returns the effective bounds for a zero-based page index.
// Page-local DSC bounds take precedence; missing page-local bounds fall back
// to the document-level box. When no %%Page sections were declared, index 0
// addresses the single document page.
func (i Info) PageBoundsAt(index int) (Box, bool) {
	if index < 0 {
		return Box{}, false
	}
	if len(i.PageDetails) == 0 {
		if index != 0 {
			return Box{}, false
		}
		return i.PageBounds()
	}
	if index >= len(i.PageDetails) {
		return Box{}, false
	}
	if bounds, ok := i.PageDetails[index].Bounds(); ok {
		return bounds, true
	}
	return i.PageBounds()
}

// RasterDimensionsAt calculates pixel dimensions for one page using its
// effective page-local bounds. Explicit width and height retain the same
// exact-size behavior as RasterDimensions.
func (i Info) RasterDimensionsAt(index int, dpi float64, width, height int) (RasterSize, error) {
	if math.IsNaN(dpi) || math.IsInf(dpi, 0) || dpi < 0 || width < 0 || height < 0 {
		return RasterSize{}, ErrInvalidRasterOptions
	}
	if dpi == 0 {
		dpi = 72
	}
	if width > 0 && height > 0 {
		return RasterSize{Width: width, Height: height}, nil
	}
	bounds, ok := i.PageBoundsAt(index)
	if !ok {
		return RasterSize{}, ErrMissingPageBounds
	}
	pageWidth, pageHeight := bounds.Width(), bounds.Height()
	if math.IsNaN(pageWidth) || math.IsInf(pageWidth, 0) || math.IsNaN(pageHeight) || math.IsInf(pageHeight, 0) || pageWidth <= 0 || pageHeight <= 0 {
		return RasterSize{}, ErrInvalidRasterOptions
	}
	if width == 0 && height == 0 {
		var err error
		width, err = pixelsFromPoints(pageWidth, dpi)
		if err != nil {
			return RasterSize{}, err
		}
		height, err = pixelsFromPoints(pageHeight, dpi)
		if err != nil {
			return RasterSize{}, err
		}
	} else if width > 0 {
		var err error
		height, err = scaledDimension(float64(width)*pageHeight/pageWidth)
		if err != nil {
			return RasterSize{}, err
		}
	} else {
		var err error
		width, err = scaledDimension(float64(height)*pageWidth/pageHeight)
		if err != nil {
			return RasterSize{}, err
		}
	}
	return RasterSize{Width: width, Height: height}, nil
}

// PageBounds returns the most precise available document bounds.
func (i Info) PageBounds() (Box, bool) {
	if i.HiResBoundingBox != nil {
		return *i.HiResBoundingBox, true
	}
	if i.BoundingBox != nil {
		return *i.BoundingBox, true
	}
	return Box{}, false
}


// dscLineBounds returns the end of a DSC line and the first byte after its
// terminator. It recognizes LF, CR, and CRLF; an unterminated final line ends
// at len(source) and is still a line.
func dscLineBounds(source []byte, start int) (lineEnd, next int) {
	lineEnd = start
	for lineEnd < len(source) && source[lineEnd] != '\n' && source[lineEnd] != '\r' {
		lineEnd++
	}
	next = lineEnd
	if next < len(source) {
		if source[next] == '\r' && next+1 < len(source) && source[next+1] == '\n' {
			next += 2
		} else {
			next++
		}
	}
	return lineEnd, next
}

func parseDSC(source []byte, info *Info) error {
	currentPage := -1
	pageOrdinals := make(map[int]struct{})
	pagesDeclared := false
	documentDepth := 0
	// DSC comments may be followed by arbitrary binary payloads. A normal
	// line scanner would interpret payload bytes that happen to begin with
	// "%%" as metadata, potentially corrupting page bounds or rejecting an
	// otherwise valid EPS. Walk source offsets so BeginBinary/BeginData can
	// skip their declared payloads exactly.
	//
	// Embedded documents have their own DSC namespace. Their page and document
	// metadata must not leak into the containing document, but their binary
	// payload declarations still need to be honored while walking the source.
	for offset := 0; offset < len(source); {
		lineStart := offset
		lineEnd, nextOffset := dscLineBounds(source, lineStart)
		if lineEnd-lineStart > maxDSCLine {
			return fmt.Errorf("%w: DSC line exceeds %d bytes", ErrInvalidDSC, maxDSCLine)
		}
		line := string(source[lineStart:lineEnd])
		offset = nextOffset
		if line == "%%BeginDocument" || strings.HasPrefix(line, "%%BeginDocument:") {
			if documentDepth >= maxDSCEmbeddedDepth {
				return fmt.Errorf("%w: embedded document nesting exceeds %d levels", ErrInvalidDSC, maxDSCEmbeddedDepth)
			}
			documentDepth++
			continue
		}
		if line == "%%EndDocument" {
			if documentDepth == 0 {
				return fmt.Errorf("%w: EndDocument without matching BeginDocument", ErrInvalidDSC)
			}
			documentDepth--
			continue
		}
		// Trailer metadata is document-scoped. Do not let page-level comments
		// that follow %%Trailer attach to the final page encountered in the body.
		if line == "%%Trailer" {
			if documentDepth == 0 {
				currentPage = -1
			}
			continue
		}
		if !strings.HasPrefix(line, "%%") {
			continue
		}
		key, value, ok := strings.Cut(line[2:], ":")
		if !ok {
			continue
		}
		value = strings.TrimSpace(value)
		if documentDepth > 0 && key != "BeginBinary" && key != "BeginData" {
			continue
		}
		switch key {
		case "Page":
			if len(info.PageDetails) >= maxDSCPages {
				return fmt.Errorf("%w: page declarations exceed %d", ErrInvalidDSC, maxDSCPages)
			}
			fields := strings.Fields(value)
			if len(fields) < 2 {
				return fmt.Errorf("%w: Page: expected a label and ordinal, got %q", ErrInvalidDSC, value)
			}
			ordinal, err := strconv.Atoi(fields[len(fields)-1])
			if err != nil || ordinal < 1 {
				return fmt.Errorf("%w: Page: invalid ordinal in %q", ErrInvalidDSC, value)
			}
			if _, exists := pageOrdinals[ordinal]; exists {
				return fmt.Errorf("%w: Page: duplicate ordinal %d", ErrInvalidDSC, ordinal)
			}
			pageOrdinals[ordinal] = struct{}{}
			label := strings.Join(fields[:len(fields)-1], " ")
			info.PageDetails = append(info.PageDetails, Page{Label: label, Ordinal: ordinal})
			currentPage = len(info.PageDetails) - 1
		case "PageBoundingBox":
			box, present, err := parseBox(value, false)
			if err != nil {
				return fmt.Errorf("%w: PageBoundingBox: %v", ErrInvalidDSC, err)
			}
			if present && currentPage >= 0 {
				if err := setDSCBox(&info.PageDetails[currentPage].BoundingBox, box, "PageBoundingBox"); err != nil {
					return err
				}
			}
		case "PageHiResBoundingBox":
			box, present, err := parseBox(value, true)
			if err != nil {
				return fmt.Errorf("%w: PageHiResBoundingBox: %v", ErrInvalidDSC, err)
			}
			if present && currentPage >= 0 {
				if err := setDSCBox(&info.PageDetails[currentPage].HiResBoundingBox, box, "PageHiResBoundingBox"); err != nil {
					return err
				}
			}
		case "BeginBinary":
			count, err := strconv.ParseUint(value, 10, 64)
			if err != nil || count > uint64(len(source)-offset) {
				return fmt.Errorf("%w: BeginBinary: invalid byte count %q", ErrInvalidDSC, value)
			}
			offset += int(count)
		case "BeginData":
			fields := strings.Fields(value)
			if len(fields) == 0 || len(fields) > 3 {
				return fmt.Errorf("%w: BeginData: invalid declaration %q", ErrInvalidDSC, value)
			}
			count, err := strconv.ParseUint(fields[0], 10, 64)
			if err != nil {
				return fmt.Errorf("%w: BeginData: invalid count %q", ErrInvalidDSC, fields[0])
			}
			unit := "Bytes"
			encodingSeen := false
			unitSeen := false
			for _, field := range fields[1:] {
				switch strings.ToLower(field) {
				case "ascii", "hex", "hexadecimal", "binary":
					if encodingSeen {
						return fmt.Errorf("%w: BeginData: duplicate data encoding in %q", ErrInvalidDSC, value)
					}
					encodingSeen = true
				case "bytes", "lines":
					if unitSeen {
						return fmt.Errorf("%w: BeginData: duplicate data unit in %q", ErrInvalidDSC, value)
					}
					unitSeen = true
					if strings.EqualFold(field, "Lines") {
						unit = "Lines"
					}
				default:
					return fmt.Errorf("%w: BeginData: unsupported declaration %q", ErrInvalidDSC, value)
				}
			}
			if unit == "Bytes" {
				if count > uint64(len(source)-offset) {
					return fmt.Errorf("%w: BeginData: byte count exceeds remaining source", ErrInvalidDSC)
				}
				offset += int(count)
			} else {
				for line := uint64(0); line < count; line++ {
					if offset >= len(source) {
						return fmt.Errorf("%w: BeginData: line count exceeds remaining source", ErrInvalidDSC)
					}
					_, nextOffset := dscLineBounds(source, offset)
					offset = nextOffset
				}
			}
		case "BoundingBox":
			box, present, err := parseBox(value, false)
			if err != nil { return fmt.Errorf("%w: BoundingBox: %v", ErrInvalidDSC, err) }
			if present {
				if err := setDSCBox(&info.BoundingBox, box, "BoundingBox"); err != nil {
					return err
				}
			}
		case "HiResBoundingBox":
			box, present, err := parseBox(value, true)
			if err != nil { return fmt.Errorf("%w: HiResBoundingBox: %v", ErrInvalidDSC, err) }
			if present {
				if err := setDSCBox(&info.HiResBoundingBox, box, "HiResBoundingBox"); err != nil {
					return err
				}
			}
		case "Pages":
			if value != "(atend)" {
				fields := strings.Fields(value)
				if len(fields) != 1 {
					return fmt.Errorf("%w: Pages: expected one non-negative count, got %q", ErrInvalidDSC, value)
				}
				n, err := strconv.Atoi(fields[0])
				if err != nil || n < 0 {
					return fmt.Errorf("%w: Pages: invalid count %q", ErrInvalidDSC, value)
				}
				if n > maxDSCPages {
					return fmt.Errorf("%w: Pages: count exceeds %d", ErrInvalidDSC, maxDSCPages)
				}
				if pagesDeclared && info.Pages != n {
					return fmt.Errorf("%w: conflicting Pages declarations: %d and %d", ErrInvalidDSC, info.Pages, n)
				}
				info.Pages = n
				pagesDeclared = true
			}
		case "PageOrder":
			switch value {
			case "Ascend", "Descend", "Special":
			default:
				return fmt.Errorf("%w: PageOrder: unsupported value %q", ErrInvalidDSC, value)
			}
			if info.PageOrder != "" && info.PageOrder != value {
				return fmt.Errorf("%w: conflicting PageOrder declarations: %q and %q", ErrInvalidDSC, info.PageOrder, value)
			}
			info.PageOrder = value
		case "Title":
			if info.Title == "" { info.Title = value }
		case "Creator":
			if info.Creator == "" { info.Creator = value }
		case "LanguageLevel":
			if info.LanguageLevel == 0 {
				n, err := strconv.Atoi(value)
				if err != nil || n < 1 || n > 3 { return fmt.Errorf("%w: LanguageLevel: invalid value %q", ErrInvalidDSC, value) }
				info.LanguageLevel = n
			}
		}
	}
	if documentDepth != 0 {
		return fmt.Errorf("%w: unterminated embedded document section", ErrInvalidDSC)
	}
	if !pagesDeclared && len(info.PageDetails) > 0 {
		info.Pages = len(info.PageDetails)
	}
	return nil
}

func setDSCBox(target **Box, box Box, key string) error {
	if *target != nil {
		if **target != box {
			return fmt.Errorf("%w: conflicting %s declarations", ErrInvalidDSC, key)
		}
		return nil
	}
	copy := box
	*target = &copy
	return nil
}

func parseBox(value string, highResolution bool) (Box, bool, error) {
	if value == "(atend)" { return Box{}, false, nil }
	fields := strings.Fields(value)
	if len(fields) != 4 { return Box{}, false, fmt.Errorf("expected four coordinates, got %q", value) }
	coords := [4]float64{}
	for i, field := range fields {
		n, err := strconv.ParseFloat(field, 64)
		if err != nil || math.IsNaN(n) || math.IsInf(n, 0) {
			return Box{}, false, fmt.Errorf("invalid coordinate %q", field)
		}
		if !highResolution && n != math.Trunc(n) {
			return Box{}, false, fmt.Errorf("integer BoundingBox coordinate required, got %q", field)
		}
		coords[i] = n
	}
	box := Box{LLX: coords[0], LLY: coords[1], URX: coords[2], URY: coords[3]}
	if box.URX < box.LLX || box.URY < box.LLY {
		return Box{}, false, fmt.Errorf("inverted rectangle %q", value)
	}
	return box, true, nil
}
