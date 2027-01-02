package render

import (
	"bytes"
	"encoding/base64"
	"encoding/xml"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"strings"
	"testing"
)

// TestRenderEPSPlanarColorImage12BitProcedurePartialFinalRowAcrossBackends
// verifies that independently supplied planar sources retain a complete first
// row and discard an incomplete second row when each procedure reaches EOF.
func TestRenderEPSPlanarColorImage12BitProcedurePartialFinalRowAcrossBackends(t *testing.T) {
	const width, height, bits = 3, 2, 12
	const maxSample = (1 << bits) - 1
	const rowBytes, partialBytes = 5, 2
	channels := [3]string{"r", "g", "b"}
	planes := [3][]byte{}
	want := make([]color.RGBA, width*height)

	for channel := 0; channel < 3; channel++ {
		samples := make([]int, width*height)
		for y := 0; y < height; y++ {
			for x := 0; x < width; x++ {
				sample := (x*613 + y*947 + channel*1103 + 127) % (maxSample + 1)
				samples[y*width+x] = sample
				if y == 0 {
					value := uint8((sample*255 + maxSample/2) / maxSample)
					switch channel {
					case 0:
						want[x].R = value
					case 1:
						want[x].G = value
					case 2:
						want[x].B = value
					}
				}
			}
		}
		planes[channel] = packPlanarColorImageSamples(samples, width, height, bits)
	}
	// Only the complete first row is painted. The incomplete second row
	// remains transparent in raster backends and zero-filled in PDF samples.
	for i := 0; i < width; i++ {
		want[i].A = 255
	}

	procedures := make([]string, 3)
	for channel, plane := range planes {
		chunk := append(append([]byte(nil), plane[:rowBytes]...), plane[rowBytes:rowBytes+partialBytes]...)
		name := channels[channel]
		procedures[channel] = fmt.Sprintf("/%sSent false def { %sSent { <> } { /%sSent true def <%x> } ifelse }",
			name, name, name, chunk)
	}

	eps := []byte(fmt.Sprintf(`%%!PS-Adobe-3.0 EPSF-3.0
%%%%BoundingBox: 0 0 %d %d
%d %d %d [1 0 0 -1 0 %d] %s %s %s true 3 colorimage
%%%%EOF
`, width, height, width, height, bits, height,
		procedures[0], procedures[1], procedures[2]))

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(eps, &pngOutput, Options{}); err != nil {
		t.Fatalf("RenderPNG: %v", err)
	}
	decodedPNG, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode PNG: %v", err)
	}
	assertPlanarRenderPixels(t, "PNG", decodedPNG, width, height, want)

	var jpegOutput bytes.Buffer
	if _, err := RenderJPEG(eps, &jpegOutput, 100, color.White, Options{}); err != nil {
		t.Fatalf("RenderJPEG: %v", err)
	}
	decodedJPEG, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode JPEG: %v", err)
	}
	if got := decodedJPEG.Bounds().Size(); got.X != width || got.Y != height {
		t.Fatalf("JPEG dimensions = %v; want %dx%d", got, width, height)
	}

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(eps, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG: %v", err)
	}
	var svgDocument svgTestImageDocument
	if err := xml.Unmarshal(svgOutput.Bytes(), &svgDocument); err != nil {
		t.Fatalf("decode SVG: %v", err)
	}
	if len(svgDocument.Images) != 1 {
		t.Fatalf("SVG image count = %d; want 1", len(svgDocument.Images))
	}
	const prefix = "data:image/png;base64,"
	if !strings.HasPrefix(svgDocument.Images[0].Href, prefix) {
		t.Fatalf("SVG image href = %q; want embedded PNG", svgDocument.Images[0].Href)
	}
	embedded, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(svgDocument.Images[0].Href, prefix))
	if err != nil {
		t.Fatalf("decode SVG image data URI: %v", err)
	}
	svgPNG, err := png.Decode(bytes.NewReader(embedded))
	if err != nil {
		t.Fatalf("decode SVG embedded PNG: %v", err)
	}
	assertPlanarRenderPixels(t, "SVG", svgPNG, width, height, want)

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(eps, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF: %v", err)
	}
	rgbStreams := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceRGB")
	if len(rgbStreams) != 1 {
		t.Fatalf("PDF RGB image stream count = %d; want 1", len(rgbStreams))
	}
	wantRGB := make([]byte, 0, len(want)*3)
	for _, pixel := range want {
		wantRGB = append(wantRGB, pixel.R, pixel.G, pixel.B)
	}
	if !bytes.Equal(rgbStreams[0], wantRGB) {
		t.Fatalf("PDF RGB samples = %v; want %v", rgbStreams[0], wantRGB)
	}
}


 
// TestRenderEPSPlanarColorImage12BitMixedSourcesPartialRowEOFAcrossBackends
// covers all non-empty mixtures of string and procedure-backed planar sources
// when procedure sources end after a complete row and a partial next row.
func TestRenderEPSPlanarColorImage12BitMixedSourcesPartialRowEOFAcrossBackends(t *testing.T) {
 const width, height, bits = 3, 2, 12
 const maxSample, rowBytes, partialBytes = (1 << bits) - 1, 5, 2
 names := [3]string{"r", "g", "b"}
 planes := [3][]byte{}
 want := make([]color.RGBA, width*height)
 for channel := 0; channel < 3; channel++ {
  samples := make([]int, width*height)
  for y := 0; y < height; y++ {
   for x := 0; x < width; x++ {
    sample := (x*613 + y*947 + channel*1103 + 127) % (maxSample + 1)
    samples[y*width+x] = sample
    if y == 0 {
     value := uint8((sample*255 + maxSample/2) / maxSample)
     switch channel { case 0: want[x].R=value; case 1: want[x].G=value; case 2: want[x].B=value }
    }
   }
  }
  planes[channel] = packPlanarColorImageSamples(samples,width,height,bits)
 }
 for x:=0; x<width; x++ { want[x].A=255 }

 for mask:=1; mask<7; mask++ {
  t.Run(fmt.Sprintf("procedure-mask-%03b",mask),func(t *testing.T) {
   definitions:=make([]string,0,3); sources:=make([]string,3)
   for channel,plane:=range planes {
    if mask&(1<<channel)==0 { sources[channel]=fmt.Sprintf("<%x>",plane); continue }
    partial:=append(append([]byte(nil),plane[:rowBytes]...),plane[rowBytes:rowBytes+partialBytes]...)
    name:=names[channel]
    definitions=append(definitions,fmt.Sprintf("/%sChunks [ <%x> <> ] def /%sIndex 0 def",name,partial,name))
    sources[channel]=fmt.Sprintf("{ %sChunks %sIndex get /%sIndex %sIndex 1 add def }",name,name,name,name)
   }
   eps:=[]byte(fmt.Sprintf(`%%!PS-Adobe-3.0 EPSF-3.0
%%%%BoundingBox: 0 0 %d %d
%s
%d %d %d [1 0 0 -1 0 %d] %s %s %s true 3 colorimage
%%%%EOF
`,width,height,strings.Join(definitions,"\n"),width,height,bits,height,sources[0],sources[1],sources[2]))

   var pngOut bytes.Buffer
   if _,err:=RenderPNG(eps,&pngOut,Options{}); err!=nil { t.Fatalf("RenderPNG: %v",err) }
   pngImage,err:=png.Decode(bytes.NewReader(pngOut.Bytes())); if err!=nil { t.Fatalf("decode PNG: %v",err) }
   assertPlanarRenderPixels(t,"PNG",pngImage,width,height,want)

   var jpegOut bytes.Buffer
   if _,err:=RenderJPEG(eps,&jpegOut,100,color.White,Options{}); err!=nil { t.Fatalf("RenderJPEG: %v",err) }
   jpegImage,err:=jpeg.Decode(bytes.NewReader(jpegOut.Bytes())); if err!=nil { t.Fatalf("decode JPEG: %v",err) }
   if got:=jpegImage.Bounds().Size(); got.X!=width || got.Y!=height { t.Fatalf("JPEG dimensions = %v; want %dx%d",got,width,height) }
   var gotRGB,wantRGB [3]int
   for i,pixel:=range want {
    x,y:=i%width,i/width; got:=color.RGBAModel.Convert(jpegImage.At(x,y)).(color.RGBA)
    gotRGB[0]+=int(got.R); gotRGB[1]+=int(got.G); gotRGB[2]+=int(got.B)
    if pixel.A==0 { pixel=color.RGBA{R:255,G:255,B:255,A:255} }
    wantRGB[0]+=int(pixel.R); wantRGB[1]+=int(pixel.G); wantRGB[2]+=int(pixel.B)
   }
   for ch:=range gotRGB { if delta:=absInt(gotRGB[ch]/len(want)-wantRGB[ch]/len(want)); delta>55 { t.Fatalf("JPEG channel %d average delta = %d",ch,delta) } }

   var svgOut bytes.Buffer
   if _,err:=RenderSVG(eps,&svgOut,Options{}); err!=nil { t.Fatalf("RenderSVG: %v",err) }
   var svgDoc svgTestImageDocument
   if err:=xml.Unmarshal(svgOut.Bytes(),&svgDoc); err!=nil { t.Fatalf("decode SVG: %v",err) }
   const prefix="data:image/png;base64,"
   if len(svgDoc.Images)!=1 || !strings.HasPrefix(svgDoc.Images[0].Href,prefix) { t.Fatalf("SVG images = %d; want one embedded PNG",len(svgDoc.Images)) }
   embedded,err:=base64.StdEncoding.DecodeString(strings.TrimPrefix(svgDoc.Images[0].Href,prefix)); if err!=nil { t.Fatalf("decode SVG data URI: %v",err) }
   svgPNG,err:=png.Decode(bytes.NewReader(embedded)); if err!=nil { t.Fatalf("decode embedded SVG PNG: %v",err) }
   assertPlanarRenderPixels(t,"SVG",svgPNG,width,height,want)

   var pdfOut bytes.Buffer
   if _,err:=RenderPDF(eps,&pdfOut,Options{}); err!=nil { t.Fatalf("RenderPDF: %v",err) }
   rgbStreams:=decodePDFFlateImageStreams(t,pdfOut.Bytes(),"/DeviceRGB")
   wantBytes:=make([]byte,0,len(want)*3)
   for _,pixel:=range want { wantBytes=append(wantBytes,pixel.R,pixel.G,pixel.B) }
   if len(rgbStreams)!=1 || !bytes.Equal(rgbStreams[0],wantBytes) { t.Fatalf("PDF RGB samples = %v; want %v",rgbStreams,wantBytes) }
   maskSamples:=decodePDFSoftMaskSamples(t,pdfOut.Bytes())
   if !bytes.Equal(maskSamples,[]byte{255,255,255,0,0,0}) { t.Fatalf("PDF soft-mask samples = %v; want [255 255 255 0 0 0]",maskSamples) }
  })
 }
}

// TestRenderEPSPlanarColorImage12BitUnequalProcedureChunkEOFEachComponent
// verifies that every independently supplied procedure plane can be the
// shortest source when its chunks end after a complete row and a partial row.
func TestRenderEPSPlanarColorImage12BitUnequalProcedureChunkEOFEachComponent(t *testing.T) {
	const width, height = 2, 3
	channels := []struct {
		name string
		want color.RGBA
	}{
		{name: "red", want: color.RGBA{G: 255, B: 255, A: 255}},
		{name: "green", want: color.RGBA{R: 255, B: 255, A: 255}},
		{name: "blue", want: color.RGBA{R: 255, G: 255, A: 255}},
	}
	for shortest, channel := range channels {
		t.Run(channel.name+"-shortest", func(t *testing.T) {
			definitions := make([]string, 0, 3)
			sources := make([]string, 3)
			for plane, name := range []string{"red", "green", "blue"} {
				chunks := "<ffffff> <ffffff> <ffffff> <>"
				if plane == shortest {
					// Three bytes complete the first row; the fourth byte is
					// an incomplete sample/row tail and must not be painted.
					chunks = "<00> <00> <00> <ff> <>"
				}
				definitions = append(definitions,
					fmt.Sprintf("/%sChunks [ %s ] def /%sIndex 0 def", name, chunks, name))
				sources[plane] = fmt.Sprintf("{ %sChunks %sIndex get /%sIndex %sIndex 1 add def }", name, name, name, name)
			}
			eps := []byte(fmt.Sprintf(`%%!PS-Adobe-3.0 EPSF-3.0
%%%%BoundingBox: 0 0 %d %d
%s
%d %d 12 [1 0 0 -1 0 %d] %s %s %s true 3 colorimage
%%%%EOF
`, width, height, strings.Join(definitions, "\n"), width, height, height,
				sources[0], sources[1], sources[2]))

			want := make([]color.RGBA, width*height)
			for x := 0; x < width; x++ {
				want[x] = channel.want
			}
			var pngOutput bytes.Buffer
			if _, err := RenderPNG(eps, &pngOutput, Options{}); err != nil {
				t.Fatalf("RenderPNG: %v", err)
			}
			pngImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
			if err != nil {
				t.Fatalf("decode PNG: %v", err)
			}
			assertPlanarRenderPixels(t, "PNG", pngImage, width, height, want)

			var jpegOutput bytes.Buffer
			if _, err := RenderJPEG(eps, &jpegOutput, 100, color.White, Options{}); err != nil {
				t.Fatalf("RenderJPEG: %v", err)
			}
			jpegImage, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
			if err != nil {
				t.Fatalf("decode JPEG: %v", err)
			}
			if got := jpegImage.Bounds().Size(); got != (image.Point{X: width, Y: height}) {
				t.Fatalf("JPEG dimensions = %v; want %dx%d", got, width, height)
			}
			var actualRGB, expectedRGB [3]int
			for index, expected := range want {
				x, y := index%width, index/width
				actual := color.RGBAModel.Convert(jpegImage.At(x, y)).(color.RGBA)
				actualRGB[0] += int(actual.R)
				actualRGB[1] += int(actual.G)
				actualRGB[2] += int(actual.B)
				if expected.A == 0 {
					expected = color.RGBA{R: 255, G: 255, B: 255, A: 255}
				}
				expectedRGB[0] += int(expected.R)
				expectedRGB[1] += int(expected.G)
				expectedRGB[2] += int(expected.B)
			}
			for component := range actualRGB {
				if delta := absInt(actualRGB[component]/len(want) - expectedRGB[component]/len(want)); delta > 55 {
					t.Fatalf("JPEG channel %d average = %d; want approximately %d (delta %d)",
						component, actualRGB[component]/len(want), expectedRGB[component]/len(want), delta)
				}
			}

			var svgOutput bytes.Buffer
			if _, err := RenderSVG(eps, &svgOutput, Options{}); err != nil {
				t.Fatalf("RenderSVG: %v", err)
			}
			var svgDocument svgTestImageDocument
			if err := xml.Unmarshal(svgOutput.Bytes(), &svgDocument); err != nil {
				t.Fatalf("decode SVG: %v", err)
			}
			const prefix = "data:image/png;base64,"
			if len(svgDocument.Images) != 1 || !strings.HasPrefix(svgDocument.Images[0].Href, prefix) {
				t.Fatalf("SVG images = %d; want one embedded PNG", len(svgDocument.Images))
			}
			embedded, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(svgDocument.Images[0].Href, prefix))
			if err != nil {
				t.Fatalf("decode SVG data URI: %v", err)
			}
			embeddedPNG, err := png.Decode(bytes.NewReader(embedded))
			if err != nil {
				t.Fatalf("decode embedded SVG PNG: %v", err)
			}
			assertPlanarRenderPixels(t, "SVG", embeddedPNG, width, height, want)

			var pdfOutput bytes.Buffer
			if _, err := RenderPDF(eps, &pdfOutput, Options{}); err != nil {
				t.Fatalf("RenderPDF: %v", err)
			}
			rgbStreams := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceRGB")
			wantRGB := make([]byte, 0, len(want)*3)
			for _, pixel := range want {
				wantRGB = append(wantRGB, pixel.R, pixel.G, pixel.B)
			}
			if len(rgbStreams) != 1 || !bytes.Equal(rgbStreams[0], wantRGB) {
				t.Fatalf("PDF RGB samples = %v; want %v", rgbStreams, wantRGB)
			}
			maskSamples := decodePDFSoftMaskSamples(t, pdfOutput.Bytes())
			if !bytes.Equal(maskSamples, []byte{255, 255, 0, 0, 0, 0}) {
				t.Fatalf("PDF soft-mask samples = %v; want [255 255 0 0 0 0]", maskSamples)
			}
		})
	}
}

// TestRenderEPSPlanarColorImage12BitProcedureEOFBeforeFirstCompleteRowAcrossBackends
// verifies that EOF before the first complete row in any one planar component
// leaves the image transparent consistently across all output backends.
func TestRenderEPSPlanarColorImage12BitProcedureEOFBeforeFirstCompleteRowAcrossBackends(t *testing.T) {
	const width, height = 2, 3
	channels := []struct {
		name string
	}{
		{name: "red"},
		{name: "green"},
		{name: "blue"},
	}

	for shortest, channel := range channels {
		t.Run(channel.name+"-shortest", func(t *testing.T) {
			definitions := make([]string, 0, 3)
			sources := make([]string, 3)
			for plane, name := range []string{"red", "green", "blue"} {
				chunks := "<ffffff> <ffffff> <ffffff> <>"
				if plane == shortest {
					// One byte is shorter than the three-byte 12-bit scanline.
					chunks = "<00> <>"
				}
				definitions = append(definitions,
					fmt.Sprintf("/%sChunks [ %s ] def /%sIndex 0 def", name, chunks, name))
				sources[plane] = fmt.Sprintf("{ %sChunks %sIndex get /%sIndex %sIndex 1 add def }", name, name, name, name)
			}
			eps := []byte(fmt.Sprintf(`%%!PS-Adobe-3.0 EPSF-3.0
%%%%BoundingBox: 0 0 %d %d
%s
%d %d 12 [1 0 0 -1 0 %d] %s %s %s true 3 colorimage
%%%%EOF
`, width, height, strings.Join(definitions, "\n"), width, height, height,
				sources[0], sources[1], sources[2]))

			want := make([]color.RGBA, width*height)
			var pngOutput bytes.Buffer
			if _, err := RenderPNG(eps, &pngOutput, Options{}); err != nil {
				t.Fatalf("RenderPNG: %v", err)
			}
			pngImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
			if err != nil {
				t.Fatalf("decode PNG: %v", err)
			}
			assertPlanarRenderPixels(t, "PNG", pngImage, width, height, want)

			var jpegOutput bytes.Buffer
			if _, err := RenderJPEG(eps, &jpegOutput, 100, color.White, Options{}); err != nil {
				t.Fatalf("RenderJPEG: %v", err)
			}
			jpegImage, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
			if err != nil {
				t.Fatalf("decode JPEG: %v", err)
			}
			if got := jpegImage.Bounds().Size(); got != (image.Point{X: width, Y: height}) {
				t.Fatalf("JPEG dimensions = %v; want %dx%d", got, width, height)
			}
			for y := 0; y < height; y++ {
				for x := 0; x < width; x++ {
					got := color.RGBAModel.Convert(jpegImage.At(x, y)).(color.RGBA)
					if got.R < 245 || got.G < 245 || got.B < 245 {
						t.Errorf("JPEG pixel (%d,%d) = %+v; want white background for fully transparent image", x, y, got)
					}
				}
			}

			var svgOutput bytes.Buffer
			if _, err := RenderSVG(eps, &svgOutput, Options{}); err != nil {
				t.Fatalf("RenderSVG: %v", err)
			}
			var svgDocument svgTestImageDocument
			if err := xml.Unmarshal(svgOutput.Bytes(), &svgDocument); err != nil {
				t.Fatalf("decode SVG: %v", err)
			}
			const prefix = "data:image/png;base64,"
			if len(svgDocument.Images) != 1 || !strings.HasPrefix(svgDocument.Images[0].Href, prefix) {
				t.Fatalf("SVG images = %d; want one embedded PNG", len(svgDocument.Images))
			}
			embedded, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(svgDocument.Images[0].Href, prefix))
			if err != nil {
				t.Fatalf("decode SVG data URI: %v", err)
			}
			embeddedPNG, err := png.Decode(bytes.NewReader(embedded))
			if err != nil {
				t.Fatalf("decode embedded SVG PNG: %v", err)
			}
			assertPlanarRenderPixels(t, "SVG", embeddedPNG, width, height, want)

			var pdfOutput bytes.Buffer
			if _, err := RenderPDF(eps, &pdfOutput, Options{}); err != nil {
				t.Fatalf("RenderPDF: %v", err)
			}
			rgbStreams := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceRGB")
			wantRGB := make([]byte, width*height*3)
			if len(rgbStreams) != 1 || !bytes.Equal(rgbStreams[0], wantRGB) {
				t.Fatalf("PDF RGB samples = %v; want all-zero samples %v", rgbStreams, wantRGB)
			}
			maskSamples := decodePDFSoftMaskSamples(t, pdfOutput.Bytes())
			wantMask := make([]byte, width*height)
			if !bytes.Equal(maskSamples, wantMask) {
				t.Fatalf("PDF soft-mask samples = %v; want all-zero samples %v", maskSamples, wantMask)
			}
		})
	}
}

// TestRenderEPSPlanarColorImage12BitMixedSourcesEOFBeforeFirstCompleteRowAcrossBackends
// covers every non-empty mixture of string and procedure planar sources when
// each procedure-backed component independently reaches EOF before a full row.
func TestRenderEPSPlanarColorImage12BitMixedSourcesEOFBeforeFirstCompleteRowAcrossBackends(t *testing.T) {
	const width, height = 2, 3
	names := [3]string{"red", "green", "blue"}

	for mask := 1; mask < 8; mask++ {
		for shortest := 0; shortest < 3; shortest++ {
			if mask&(1<<shortest) == 0 {
				continue
			}
			t.Run(fmt.Sprintf("procedure-mask-%03b/%s-shortest", mask, names[shortest]), func(t *testing.T) {
				definitions := make([]string, 0, 3)
				sources := make([]string, 3)
				for plane, name := range names {
					if mask&(1<<plane) == 0 {
						sources[plane] = "<ffffffffffffffffff>"
						continue
					}
					chunks := "<ffffff> <>"
					if plane == shortest {
						// A single byte cannot complete the three-byte scanline.
						chunks = "<00> <>"
					}
					definitions = append(definitions,
						fmt.Sprintf("/%sChunks [ %s ] def /%sIndex 0 def", name, chunks, name))
					sources[plane] = fmt.Sprintf("{ %sChunks %sIndex get /%sIndex %sIndex 1 add def }", name, name, name, name)
				}
				eps := []byte(fmt.Sprintf(`%%!PS-Adobe-3.0 EPSF-3.0
%%%%BoundingBox: 0 0 %d %d
%s
%d %d 12 [1 0 0 -1 0 %d] %s %s %s true 3 colorimage
%%%%EOF
`, width, height, strings.Join(definitions, "\n"), width, height, height,
					sources[0], sources[1], sources[2]))

				want := make([]color.RGBA, width*height)
				var pngOutput bytes.Buffer
				if _, err := RenderPNG(eps, &pngOutput, Options{}); err != nil {
					t.Fatalf("RenderPNG: %v", err)
				}
				pngImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
				if err != nil {
					t.Fatalf("decode PNG: %v", err)
				}
				assertPlanarRenderPixels(t, "PNG", pngImage, width, height, want)

				var jpegOutput bytes.Buffer
				if _, err := RenderJPEG(eps, &jpegOutput, 100, color.White, Options{}); err != nil {
					t.Fatalf("RenderJPEG: %v", err)
				}
				jpegImage, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
				if err != nil {
					t.Fatalf("decode JPEG: %v", err)
				}
				if got := jpegImage.Bounds().Size(); got != (image.Point{X: width, Y: height}) {
					t.Fatalf("JPEG dimensions = %v; want %dx%d", got, width, height)
				}
				for y := 0; y < height; y++ {
					for x := 0; x < width; x++ {
						got := color.RGBAModel.Convert(jpegImage.At(x, y)).(color.RGBA)
						if got.R < 245 || got.G < 245 || got.B < 245 {
							t.Errorf("JPEG pixel (%d,%d) = %+v; want white background", x, y, got)
						}
					}
				}

				var svgOutput bytes.Buffer
				if _, err := RenderSVG(eps, &svgOutput, Options{}); err != nil {
					t.Fatalf("RenderSVG: %v", err)
				}
				var svgDocument svgTestImageDocument
				if err := xml.Unmarshal(svgOutput.Bytes(), &svgDocument); err != nil {
					t.Fatalf("decode SVG: %v", err)
				}
				const prefix = "data:image/png;base64,"
				if len(svgDocument.Images) != 1 || !strings.HasPrefix(svgDocument.Images[0].Href, prefix) {
					t.Fatalf("SVG images = %d; want one embedded PNG", len(svgDocument.Images))
				}
				embedded, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(svgDocument.Images[0].Href, prefix))
				if err != nil {
					t.Fatalf("decode SVG data URI: %v", err)
				}
				embeddedPNG, err := png.Decode(bytes.NewReader(embedded))
				if err != nil {
					t.Fatalf("decode embedded SVG PNG: %v", err)
				}
				assertPlanarRenderPixels(t, "SVG", embeddedPNG, width, height, want)

				var pdfOutput bytes.Buffer
				if _, err := RenderPDF(eps, &pdfOutput, Options{}); err != nil {
					t.Fatalf("RenderPDF: %v", err)
				}
				rgbStreams := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceRGB")
				if len(rgbStreams) != 1 || !bytes.Equal(rgbStreams[0], make([]byte, width*height*3)) {
					t.Fatalf("PDF RGB streams = %v; want one all-zero stream", rgbStreams)
				}
				maskSamples := decodePDFSoftMaskSamples(t, pdfOutput.Bytes())
				if !bytes.Equal(maskSamples, make([]byte, width*height)) {
					t.Fatalf("PDF soft-mask samples = %v; want all-zero mask", maskSamples)
				}
			})
		}
	}
}
