package render

import (
	"bytes"
	"context"
	"crypto/sha256"

	"github.com/jilieryuyi/go-PostScript/graphics"
)

// pdfPageImageSampleSet incrementally shares equal sample planes across pages.
// Independent indexes let identical RGB buffers be shared across distinct
// alpha masks without retaining a redundant complete-image index.
type pdfImageSamplePlaneReference struct {
	width   int
	height  int
	samples []byte
}

type pdfImageSampleDigestCacheKey struct {
	first  *byte
	length int
}

type pdfPageImageSampleSet struct {
	rgbPlanes    map[[32]byte][]pdfImageSamplePlaneReference
	grayPlanes   map[[32]byte][]pdfImageSamplePlaneReference
	alphaPlanes  map[[32]byte][]pdfImageSamplePlaneReference
	sampleDigests map[pdfImageSampleDigestCacheKey][32]byte
}

func newPDFPageImageSampleSet() *pdfPageImageSampleSet {
	return &pdfPageImageSampleSet{
		rgbPlanes:   make(map[[32]byte][]pdfImageSamplePlaneReference),
		grayPlanes:  make(map[[32]byte][]pdfImageSamplePlaneReference),
		alphaPlanes:  make(map[[32]byte][]pdfImageSamplePlaneReference),
		sampleDigests: make(map[pdfImageSampleDigestCacheKey][32]byte),
	}
}

// sharePage independently canonicalizes equal color and alpha sample planes.
// RGB data can therefore be shared when images have different alpha masks;
// page-local resource names and object numbers remain untouched.
func (set *pdfPageImageSampleSet) sharePage(page *pdfVectorPage) {
	_ = set.sharePageContext(nil, page)
}

// sharePageContext canonicalizes page sample planes while bounding cancellation
// latency during large sample hashes and byte comparisons.
func (set *pdfPageImageSampleSet) sharePageContext(ctx context.Context, page *pdfVectorPage) error {
	if set == nil || page == nil {
		return nil
	}
	if err := pdfSamplePlaneContextError(ctx); err != nil {
		return err
	}
	if set.rgbPlanes == nil {
		set.rgbPlanes = make(map[[32]byte][]pdfImageSamplePlaneReference)
	}
	if set.grayPlanes == nil {
		set.grayPlanes = make(map[[32]byte][]pdfImageSamplePlaneReference)
	}
	if set.alphaPlanes == nil {
		set.alphaPlanes = make(map[[32]byte][]pdfImageSamplePlaneReference)
	}
	for imageIndex := range page.images {
		if err := pdfSamplePlaneContextError(ctx); err != nil {
			return err
		}
		image := &page.images[imageIndex]
		var err error
		if image.ColorSpace == graphics.ImageColorSpaceGray {
			image.Gray, image.sampleDigest, err = set.shareSamplePlaneContext(
				ctx, set.grayPlanes, image.Width, image.Height, image.Gray,
			)
		} else {
			image.RGB, image.sampleDigest, err = set.shareSamplePlaneContext(
				ctx, set.rgbPlanes, image.Width, image.Height, image.RGB,
			)
		}
		if err != nil { return err }
		image.Alpha, image.alphaDigest, err = set.shareSamplePlaneContext(
			ctx, set.alphaPlanes, image.Width, image.Height, image.Alpha,
		)
		if err != nil { return err }
		image.sampleDigestsValid = true
	}
	return nil
}

func sharePDFImageSamplePlane(index map[[32]byte][]pdfImageSamplePlaneReference, width, height int, samples []byte) []byte {
	shared, _ := sharePDFImageSamplePlaneWithDigest(index, width, height, samples)
	return shared
}

// sharePDFImageSamplePlaneWithDigest returns the canonical sample slice and
// its content digest so PDF object deduplication can reuse the hashing work.
func sharePDFImageSamplePlaneWithDigest(index map[[32]byte][]pdfImageSamplePlaneReference, width, height int, samples []byte) ([]byte, [32]byte) {
	shared, digest, _ := sharePDFImageSamplePlaneWithDigestContext(nil, index, width, height, samples)
	return shared, digest
}

const pdfSamplePlaneChunkSize = 32 * 1024

func pdfSamplePlaneContextError(ctx context.Context) error {
	if ctx == nil { return nil }
	return ctx.Err()
}

func pdfSamplePlaneDigestContext(ctx context.Context, samples []byte) ([32]byte, error) {
	// The common PDF page-collection path has no cancellation context. Use
	// the standard one-shot implementation there instead of allocating a
	// streaming hasher and iterating over fixed-size chunks.
	if ctx == nil {
		return sha256.Sum256(samples), nil
	}
	hasher := sha256.New()
	for offset := 0; offset < len(samples); {
		if err := pdfSamplePlaneContextError(ctx); err != nil { return [32]byte{}, err }
		end := len(samples)
		if len(samples)-offset > pdfSamplePlaneChunkSize { end = offset + pdfSamplePlaneChunkSize }
		_, _ = hasher.Write(samples[offset:end])
		offset = end
	}
	var digest [32]byte
	copy(digest[:], hasher.Sum(nil))
	return digest, nil
}

func pdfSamplePlanesEqualContext(ctx context.Context, left, right []byte) (bool, error) {
	if len(left) != len(right) { return false, nil }
	for offset := 0; offset < len(left); {
		if err := pdfSamplePlaneContextError(ctx); err != nil { return false, err }
		end := len(left)
		if len(left)-offset > pdfSamplePlaneChunkSize { end = offset + pdfSamplePlaneChunkSize }
		if !bytes.Equal(left[offset:end], right[offset:end]) { return false, nil }
		offset = end
	}
	return true, nil
}

// shareSamplePlaneContext memoizes the digest of each exact sample backing
// buffer. Page resources can refer to the same immutable plane more than once;
// hashing it once is sufficient even when the plane participates in separate
// RGB, Gray, or alpha indexes.
func (set *pdfPageImageSampleSet) shareSamplePlaneContext(ctx context.Context, index map[[32]byte][]pdfImageSamplePlaneReference, width, height int, samples []byte) ([]byte, [32]byte, error) {
	if err := pdfSamplePlaneContextError(ctx); err != nil {
		return nil, [32]byte{}, err
	}
	if len(samples) == 0 {
		return sharePDFImageSamplePlaneWithDigestContext(ctx, index, width, height, samples)
	}
	key := pdfImageSampleDigestCacheKey{first: &samples[0], length: len(samples)}
	digest, cached := set.sampleDigests[key]
	if !cached {
		var err error
		digest, err = pdfSamplePlaneDigestContext(ctx, samples)
		if err != nil {
			return nil, [32]byte{}, err
		}
	}
	shared, sharedDigest, err := sharePDFImageSamplePlaneWithKnownDigestContext(ctx, index, width, height, samples, digest)
	if err != nil {
		return nil, [32]byte{}, err
	}
	// Publish a newly computed digest only after canonicalization succeeds.
	// A cancellation during collision comparison must not leave a partial
	// operation's cache entry behind.
	// A distinct buffer that deduplicates to an existing canonical plane is
	// no longer referenced by the page resource, so do not retain its digest.
	if len(shared) > 0 && &shared[0] != key.first {
		delete(set.sampleDigests, key)
	} else if !cached {
		if set.sampleDigests == nil {
			set.sampleDigests = make(map[pdfImageSampleDigestCacheKey][32]byte)
		}
		set.sampleDigests[key] = digest
	}
	return shared, sharedDigest, nil
}

// sharePDFImageSamplePlaneWithDigestContext returns the canonical sample slice
// and digest, checking cancellation at bounded intervals during hashing and
// collision verification.
func sharePDFImageSamplePlaneWithDigestContext(ctx context.Context, index map[[32]byte][]pdfImageSamplePlaneReference, width, height int, samples []byte) ([]byte, [32]byte, error) {
	if err := pdfSamplePlaneContextError(ctx); err != nil { return nil, [32]byte{}, err }
	sampleDigest, err := pdfSamplePlaneDigestContext(ctx, samples)
	if err != nil { return nil, [32]byte{}, err }
	return sharePDFImageSamplePlaneWithKnownDigestContext(ctx, index, width, height, samples, sampleDigest)
}

func sharePDFImageSamplePlaneWithKnownDigestContext(ctx context.Context, index map[[32]byte][]pdfImageSamplePlaneReference, width, height int, samples []byte, sampleDigest [32]byte) ([]byte, [32]byte, error) {
	if err := pdfSamplePlaneContextError(ctx); err != nil { return nil, [32]byte{}, err }
	if len(samples) == 0 { return samples, sampleDigest, nil }
	digest := pdfImageResourceDigestParts(width, height, false, sampleDigest, [32]byte{})
	for _, existing := range index[digest] {
		if err := pdfSamplePlaneContextError(ctx); err != nil { return nil, [32]byte{}, err }
		if existing.width != width || existing.height != height { continue }
		equal, compareErr := pdfSamplePlanesEqualContext(ctx, existing.samples, samples)
		if compareErr != nil { return nil, [32]byte{}, compareErr }
		if equal { return existing.samples, sampleDigest, nil }
	}
	index[digest] = append(index[digest], pdfImageSamplePlaneReference{
		width: width, height: height, samples: samples,
	})
	return samples, sampleDigest, nil
}

// release drops the temporary lookup indexes after page collection. Page image
// slices keep their canonical sample buffers alive for PDF serialization.
func (set *pdfPageImageSampleSet) release() {
	if set == nil {
		return
	}
	set.rgbPlanes = nil
	set.grayPlanes = nil
	set.alphaPlanes = nil
	set.sampleDigests = nil
}

// sharePDFPageImageSamples retains the batch helper used by tests and callers
// that already hold a complete page collection.
func sharePDFPageImageSamples(pages []pdfVectorPage) {
	set := newPDFPageImageSampleSet()
	for pageIndex := range pages {
		set.sharePage(&pages[pageIndex])
	}
}
