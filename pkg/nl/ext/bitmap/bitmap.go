// Package bitmap is NetLogo's bitmap extension.
//
// Images stay in memory. import and export are the only primitives that
// touch files, and they do that through the host's file helpers.
package bitmap

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"path/filepath"
	"strings"

	"gonetlogo/pkg/nl/ext"
)

func init() {
	ext.Register(ext.Extension{
		Name: "bitmap",
		Prims: []ext.Prim{
			{Name: "import", Argc: 1, Kind: ext.Reporter, Run: importFile},
			{Name: "export", Argc: 2, Kind: ext.Command, Run: exportFile},
			{Name: "width", Argc: 1, Kind: ext.Reporter, Run: width},
			{Name: "height", Argc: 1, Kind: ext.Reporter, Run: height},
			{Name: "scaled", Argc: 3, Kind: ext.Reporter, Run: scaled},
			{Name: "to-grayscale", Argc: 1, Kind: ext.Reporter, Run: toGrayscale},
			{Name: "channel", Argc: 2, Kind: ext.Reporter, Run: channel},
			{Name: "difference-rgb", Argc: 2, Kind: ext.Reporter, Run: difference},
			{Name: "copy-to-pcolors", Argc: 2, Kind: ext.Command, Run: copyPcolors},
			{Name: "copy-to-drawing", Argc: 3, Kind: ext.Command, Run: copyDrawing},
			{Name: "from-view", Kind: ext.Reporter, Run: fromView},
			{Name: "from-base64", Argc: 1, Kind: ext.Reporter, Run: fromBase64},
		},
	})
}

// Image is an RGBA picture. Pix is row-major, top to bottom, four bytes
// per pixel. Coordinates grow right and down.
type Image struct {
	W, H int
	Pix  []byte
}

// New returns a transparent image.
func New(w, h int) *Image {
	return &Image{W: w, H: h, Pix: make([]byte, w*h*4)}
}

func (im *Image) At(x, y int) (r, g, b, a byte) {
	i := (y*im.W + x) * 4
	return im.Pix[i], im.Pix[i+1], im.Pix[i+2], im.Pix[i+3]
}

func (im *Image) Set(x, y int, r, g, b, a byte) {
	i := (y*im.W + x) * 4
	im.Pix[i], im.Pix[i+1], im.Pix[i+2], im.Pix[i+3] = r, g, b, a
}

// Dump prints the width and height, not the pixels.
func (im *Image) Dump() string {
	if im == nil {
		return "{{bitmap: 0 0}}"
	}
	return fmt.Sprintf("{{bitmap: %d %d}}", im.W, im.H)
}

func (im *Image) rgba() *image.RGBA {
	dst := image.NewRGBA(image.Rect(0, 0, im.W, im.H))
	copy(dst.Pix, im.Pix)
	return dst
}

// Decode reads a PNG, JPEG, or GIF.
func Decode(data []byte) (*Image, error) {
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if w < 1 || h < 1 {
		return nil, fmt.Errorf("image is empty")
	}
	out := New(w, h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			r, g, bv, a := src.At(b.Min.X+x, b.Min.Y+y).RGBA()
			out.Set(x, y, byte(r>>8), byte(g>>8), byte(bv>>8), byte(a>>8))
		}
	}
	return out, nil
}

// Encode writes PNG, JPEG, or GIF based on the file name.
// Any other suffix is an error. A name without a suffix is written as PNG.
func Encode(im *Image, filename string) ([]byte, error) {
	if im == nil || im.W < 1 || im.H < 1 {
		return nil, fmt.Errorf("bitmap:export expected an image")
	}
	var buf bytes.Buffer
	img := im.rgba()
	switch strings.ToLower(filepath.Ext(filename)) {
	case "", ".png":
		if err := png.Encode(&buf, img); err != nil {
			return nil, err
		}
	case ".jpg", ".jpeg":
		if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 90}); err != nil {
			return nil, err
		}
	case ".gif":
		if err := gif.Encode(&buf, img, nil); err != nil {
			return nil, err
		}
	default:
		return nil, fmt.Errorf("bitmap:export does not support %s files", filepath.Ext(filename))
	}
	return buf.Bytes(), nil
}

// Scaled reports a nearest-neighbor copy of the given pixel size.
func (im *Image) Scaled(w, h int) (*Image, error) {
	if im == nil || im.W < 1 || im.H < 1 {
		return nil, fmt.Errorf("bitmap:scaled expected an image")
	}
	if w < 1 || h < 1 {
		return nil, fmt.Errorf("bitmap:scaled width and height must be at least 1")
	}
	out := New(w, h)
	for y := 0; y < h; y++ {
		sy := y * im.H / h
		for x := 0; x < w; x++ {
			sx := x * im.W / w
			r, g, b, a := im.At(sx, sy)
			out.Set(x, y, r, g, b, a)
		}
	}
	return out, nil
}

// Grayscale uses the Rec. 601 weights and keeps the alpha channel.
func (im *Image) Grayscale() *Image {
	out := New(im.W, im.H)
	for y := 0; y < im.H; y++ {
		for x := 0; x < im.W; x++ {
			r, g, b, a := im.At(x, y)
			y8 := byte((299*int(r) + 587*int(g) + 114*int(b)) / 1000)
			out.Set(x, y, y8, y8, y8, a)
		}
	}
	return out
}

// Channel extracts one channel into a grayscale image.
// 0 is alpha, 1 is red, 2 is green, and 3 is blue.
func (im *Image) Channel(ch int) (*Image, error) {
	if ch < 0 || ch > 3 {
		return nil, fmt.Errorf("bitmap:channel expected 0, 1, 2, or 3")
	}
	out := New(im.W, im.H)
	for y := 0; y < im.H; y++ {
		for x := 0; x < im.W; x++ {
			r, g, b, a := im.At(x, y)
			v := a
			switch ch {
			case 1:
				v = r
			case 2:
				v = g
			case 3:
				v = b
			}
			out.Set(x, y, v, v, v, 255)
		}
	}
	return out, nil
}

// DifferenceRGB is the absolute per-channel difference. The images must
// be the same size. The result is opaque.
func DifferenceRGB(a, b *Image) (*Image, error) {
	if a == nil || b == nil || a.W != b.W || a.H != b.H {
		return nil, fmt.Errorf("bitmap:difference-rgb images must be the same width and height")
	}
	out := New(a.W, a.H)
	for i := 0; i < len(out.Pix); i += 4 {
		out.Pix[i] = absByte(a.Pix[i], b.Pix[i])
		out.Pix[i+1] = absByte(a.Pix[i+1], b.Pix[i+1])
		out.Pix[i+2] = absByte(a.Pix[i+2], b.Pix[i+2])
		out.Pix[i+3] = 255
	}
	return out, nil
}

func absByte(a, b byte) byte {
	if a > b {
		return a - b
	}
	return b - a
}

func need(ctx ext.Context, v any, prim string) (*Image, error) {
	obj, ok := ctx.Unwrap(v, "bitmap")
	if !ok {
		return nil, fmt.Errorf("%s expected a bitmap, got %s", prim, ctx.TypeName(v))
	}
	im, ok := obj.(*Image)
	if !ok || im == nil {
		return nil, fmt.Errorf("%s expected a bitmap, got %s", prim, ctx.TypeName(v))
	}
	return im, nil
}

func importFile(ctx ext.Context, args []any) (any, error) {
	path, ok := ctx.AsString(args[0])
	if !ok {
		return nil, fmt.Errorf("bitmap:import expected a string, got %s", ctx.TypeName(args[0]))
	}
	data, err := ctx.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("bitmap:import: %s", err.Error())
	}
	im, err := Decode(data)
	if err != nil {
		return nil, fmt.Errorf("bitmap:import: cannot decode %s: %s", path, err.Error())
	}
	return ctx.Wrap("bitmap", im), nil
}

func exportFile(ctx ext.Context, args []any) (any, error) {
	im, err := need(ctx, args[0], "bitmap:export")
	if err != nil {
		return nil, err
	}
	path, ok := ctx.AsString(args[1])
	if !ok {
		return nil, fmt.Errorf("bitmap:export expected a file name, got %s", ctx.TypeName(args[1]))
	}
	data, err := Encode(im, path)
	if err != nil {
		return nil, err
	}
	if err := ctx.WriteFile(path, data); err != nil {
		return nil, fmt.Errorf("bitmap:export: %s", err.Error())
	}
	return nil, nil
}

func width(ctx ext.Context, args []any) (any, error) {
	im, err := need(ctx, args[0], "bitmap:width")
	if err != nil {
		return nil, err
	}
	return ctx.Number(float64(im.W)), nil
}

func height(ctx ext.Context, args []any) (any, error) {
	im, err := need(ctx, args[0], "bitmap:height")
	if err != nil {
		return nil, err
	}
	return ctx.Number(float64(im.H)), nil
}

func scaled(ctx ext.Context, args []any) (any, error) {
	im, err := need(ctx, args[0], "bitmap:scaled")
	if err != nil {
		return nil, err
	}
	w, ok := ctx.AsInt(args[1])
	h, ok2 := ctx.AsInt(args[2])
	if !ok || !ok2 {
		return nil, fmt.Errorf("bitmap:scaled expected integer width and height")
	}
	out, err := im.Scaled(w, h)
	if err != nil {
		return nil, err
	}
	return ctx.Wrap("bitmap", out), nil
}

func toGrayscale(ctx ext.Context, args []any) (any, error) {
	im, err := need(ctx, args[0], "bitmap:to-grayscale")
	if err != nil {
		return nil, err
	}
	return ctx.Wrap("bitmap", im.Grayscale()), nil
}

func channel(ctx ext.Context, args []any) (any, error) {
	im, err := need(ctx, args[0], "bitmap:channel")
	if err != nil {
		return nil, err
	}
	ch, ok := ctx.AsInt(args[1])
	if !ok {
		return nil, fmt.Errorf("bitmap:channel expected an integer from 0 to 3, got %s", ctx.TypeName(args[1]))
	}
	out, err := im.Channel(ch)
	if err != nil {
		return nil, err
	}
	return ctx.Wrap("bitmap", out), nil
}

func difference(ctx ext.Context, args []any) (any, error) {
	a, err := need(ctx, args[0], "bitmap:difference-rgb")
	if err != nil {
		return nil, err
	}
	b, err := need(ctx, args[1], "bitmap:difference-rgb")
	if err != nil {
		return nil, err
	}
	out, err := DifferenceRGB(a, b)
	if err != nil {
		return nil, err
	}
	return ctx.Wrap("bitmap", out), nil
}

func copyPcolors(ctx ext.Context, args []any) (any, error) {
	im, err := need(ctx, args[0], "bitmap:copy-to-pcolors")
	if err != nil {
		return nil, err
	}
	asNetLogo, ok := ctx.AsBool(args[1])
	if !ok {
		return nil, fmt.Errorf("bitmap:copy-to-pcolors expected true or false, got %s", ctx.TypeName(args[1]))
	}
	minX, maxX, minY, maxY := ctx.WorldBounds()
	pw := maxX - minX + 1
	ph := maxY - minY + 1
	if pw < 1 || ph < 1 {
		return nil, fmt.Errorf("bitmap:copy-to-pcolors found an empty world")
	}
	scaled, err := im.Scaled(pw, ph)
	if err != nil {
		return nil, err
	}
	for py := maxY; py >= minY; py-- {
		for px := minX; px <= maxX; px++ {
			r, g, b, a := scaled.At(px-minX, maxY-py)
			if a == 0 {
				continue
			}
			ctx.SetPatchColor(px, py, int(r), int(g), int(b), asNetLogo)
		}
	}
	return nil, nil
}

func copyDrawing(ctx ext.Context, args []any) (any, error) {
	im, err := need(ctx, args[0], "bitmap:copy-to-drawing")
	if err != nil {
		return nil, err
	}
	x, ok := ctx.AsInt(args[1])
	y, ok2 := ctx.AsInt(args[2])
	if !ok || !ok2 {
		return nil, fmt.Errorf("bitmap:copy-to-drawing expected integer pixel coordinates")
	}
	if err := ctx.BlitDrawing(im.W, im.H, im.Pix, x, y); err != nil {
		return nil, err
	}
	return nil, nil
}

func fromBase64(ctx ext.Context, args []any) (any, error) {
	s, ok := ctx.AsString(args[0])
	if !ok {
		return nil, fmt.Errorf("bitmap:from-base64 expected a string, got %s", ctx.TypeName(args[0]))
	}
	raw, err := base64.StdEncoding.DecodeString(strings.Map(func(r rune) rune {
		switch r {
		case ' ', '\n', '\r', '\t':
			return -1
		default:
			return r
		}
	}, s))
	if err != nil {
		return nil, fmt.Errorf("bitmap:from-base64: the data is not base64")
	}
	im, err := Decode(raw)
	if err != nil {
		return nil, fmt.Errorf("bitmap:from-base64: %s", err.Error())
	}
	return ctx.Wrap("bitmap", im), nil
}

func fromView(ctx ext.Context, _ []any) (any, error) {
	w, h, pix, err := ctx.RenderView()
	if err != nil {
		return nil, fmt.Errorf("bitmap:from-view: %s", err.Error())
	}
	if w < 1 || h < 1 || len(pix) < w*h*4 {
		return nil, fmt.Errorf("bitmap:from-view found an empty view")
	}
	return ctx.Wrap("bitmap", &Image{W: w, H: h, Pix: append([]byte(nil), pix...)}), nil
}
