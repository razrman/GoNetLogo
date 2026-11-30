package nl

import (
	"fmt"
	"image"
	"math"
)

// rasterInk is the pixel drawing left by bitmap:copy-to-drawing.
// It is in view pixels: one patch is patchPixels(PatchSize) pixels on a side.
// The origin is the top-left of the view, and y grows downward.
type rasterInk struct {
	w, h int
	pix  []byte
}

func patchPixels(size float64) int {
	n := int(math.Round(size))
	if n < 1 {
		return 1
	}
	return n
}

func (w *World) ensureInk() *rasterInk {
	pw := patchPixels(w.PatchSize)
	vw := w.width * pw
	vh := w.height * pw
	if vw < 1 {
		vw = 1
	}
	if vh < 1 {
		vh = 1
	}
	if w.ink != nil && w.ink.w == vw && w.ink.h == vh && len(w.ink.pix) == vw*vh*4 {
		return w.ink
	}
	w.ink = &rasterInk{w: vw, h: vh, pix: make([]byte, vw*vh*4)}
	return w.ink
}

func (w *World) blitInk(srcW, srcH int, rgba []byte, x, y int) error {
	if w == nil {
		return fmt.Errorf("bitmap:copy-to-drawing found no world")
	}
	if srcW < 1 || srcH < 1 || len(rgba) < srcW*srcH*4 {
		return fmt.Errorf("bitmap:copy-to-drawing expected an image")
	}
	dst := w.ensureInk()
	for sy := 0; sy < srcH; sy++ {
		dy := y + sy
		if dy < 0 || dy >= dst.h {
			continue
		}
		for sx := 0; sx < srcW; sx++ {
			dx := x + sx
			if dx < 0 || dx >= dst.w {
				continue
			}
			si := (sy*srcW + sx) * 4
			di := (dy*dst.w + dx) * 4
			blendOver(dst.pix, di, rgba[si], rgba[si+1], rgba[si+2], rgba[si+3])
		}
	}
	return nil
}

func blendOver(dst []byte, di int, sr, sg, sb, sa byte) {
	if sa == 0 {
		return
	}
	if sa == 255 {
		dst[di], dst[di+1], dst[di+2], dst[di+3] = sr, sg, sb, 255
		return
	}
	inv := 255 - int(sa)
	dst[di] = byte((int(sr)*int(sa) + int(dst[di])*inv) / 255)
	dst[di+1] = byte((int(sg)*int(sa) + int(dst[di+1])*inv) / 255)
	dst[di+2] = byte((int(sb)*int(sa) + int(dst[di+2])*inv) / 255)
	dst[di+3] = 255
}

// DrawingInk returns a copy of the bitmap drawing, or nil when there is none.
func (w *World) DrawingInk() (pix []byte, width, height int) {
	if w == nil || w.ink == nil || len(w.ink.pix) == 0 {
		return nil, 0, 0
	}
	return append([]byte(nil), w.ink.pix...), w.ink.w, w.ink.h
}

func (w *World) inkImage() *image.RGBA {
	if w == nil || w.ink == nil || w.ink.w < 1 || w.ink.h < 1 {
		return nil
	}
	img := image.NewRGBA(image.Rect(0, 0, w.ink.w, w.ink.h))
	copy(img.Pix, w.ink.pix)
	return img
}

// renderForBitmap paints the world, including bitmap ink, without taking
// the world lock. The caller already holds it.
func (w *World) renderForBitmap(patchPx int) *image.RGBA {
	if w == nil {
		return image.NewRGBA(image.Rect(0, 0, 1, 1))
	}
	if patchPx < 1 {
		patchPx = 1
	}
	return w.captureView().Paint(patchPx)
}
