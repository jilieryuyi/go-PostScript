package render

import (
	"bytes"
	"fmt"
	"image/color"
	"strconv"
	"strings"

	"github.com/jilieryuyi/go-PostScript/document"
	"github.com/jilieryuyi/go-PostScript/raster"
)

type pageRange struct{ first, last int }

type pageSelection struct {
	all    bool
	ranges []pageRange
	max    int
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
		for _,existing:=range parsed.ranges {
			if first<=existing.last && last>=existing.first { return pageSelection{},fmt.Errorf("render: page selection %q contains duplicate pages",item) }
		}
		parsed.ranges=append(parsed.ranges,pageRange{first:first,last:last})
		if last>parsed.max { parsed.max=last }
	}
	return parsed,nil
}

func (s pageSelection) contains(index int) bool {
	if s.all { return true }
	page:=index+1
	for _,r:=range s.ranges { if page>=r.first && page<=r.last { return true } }
	return false
}

func (s pageSelection) validate(total int) error {
	if total<1 { return fmt.Errorf("render: document has no pages") }
	if !s.all && s.max>total { return fmt.Errorf("render: page selection exceeds document page count %d",total) }
	return nil
}

func (s pageSelection) indices(total int) []int {
	indices:=make([]int,0,total)
	if s.all {
		for i:=0;i<total;i++ { indices=append(indices,i) }
		return indices
	}
	for _,r:=range s.ranges {
		for page:=r.first;page<=r.last;page++ { indices=append(indices,page-1) }
	}
	return indices
}

func selectPageIndices(spec string,total int)([]int,error){
	selection,err:=parsePageSelection(spec);if err!=nil{return nil,err}
	if err:=selection.validate(total);err!=nil{return nil,err}
	return selection.indices(total),nil
}

// RenderPNGPageSelection renders and encodes only selected pages. Unselected
// page snapshots and PNG encodings are skipped.
func RenderPNGPageSelection(data []byte, options Options, selection string) ([][]byte, document.Info, error) {
	surfaces,info,err:=renderPagesSelected(data,options,selection)
	if err!=nil{return nil,info,err}
	pages:=make([][]byte,0,len(surfaces))
	for i,surface:=range surfaces { var output bytes.Buffer; if err:=surface.EncodePNG(&output);err!=nil{return nil,info,fmt.Errorf("render: encode PNG page %d: %w",i+1,err)};pages=append(pages,output.Bytes()) }
	return pages,info,nil
}

// RenderJPEGPageSelection renders and encodes only selected pages. A nil
// background selects opaque white for transparent source pixels.
func RenderJPEGPageSelection(data []byte, quality int, background color.Color, options Options, selection string) ([][]byte, document.Info, error) {
	if quality<1||quality>100{return nil,document.Info{},raster.ErrInvalidJPEGQuality}
	if background==nil{background=color.White}
	surfaces,info,err:=renderPagesSelected(data,options,selection)
	if err!=nil{return nil,info,err}
	pages:=make([][]byte,0,len(surfaces))
	for i,surface:=range surfaces { var output bytes.Buffer; if err:=surface.EncodeJPEG(&output,quality,background);err!=nil{return nil,info,fmt.Errorf("render: encode JPEG page %d: %w",i+1,err)};pages=append(pages,output.Bytes()) }
	return pages,info,nil
}

// RenderSVGPageSelection serializes only selected pages; paint events from
// unselected pages are discarded at each showpage boundary.
func RenderSVGPageSelection(data []byte, options Options, selection string) ([][]byte, document.Info, error) {
	return renderSVGPagesSelected(data,options,selection)
}
