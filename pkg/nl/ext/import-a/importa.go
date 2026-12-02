// Package importa is NetLogo's import-a extension.
//
// Each command takes the string resource:get returns: base64 for an
// image, and export-world text for a world.
package importa

import (
	"encoding/base64"
	"fmt"
	"math"
	"strings"

	"gonetlogo/pkg/nl/ext"
	"gonetlogo/pkg/nl/ext/bitmap"
)

func init() {
	ext.Register(ext.Extension{
		Name: "import-a",
		Prims: []ext.Prim{
			{Name: "pcolors", Argc: 1, Kind: ext.Command, Run: pcolors},
			{Name: "pcolors-rgb", Argc: 1, Kind: ext.Command, Run: pcolorsRGB},
			{Name: "drawing", Argc: 1, Kind: ext.Command, Run: drawing},
			{Name: "world", Argc: 1, Kind: ext.Command, Run: world},
		},
	})
}

func pcolors(ctx ext.Context, args []any) (any, error) {
	return paintImage(ctx, args[0], true)
}

func pcolorsRGB(ctx ext.Context, args []any) (any, error) {
	return paintImage(ctx, args[0], false)
}

func paintImage(ctx ext.Context, v any, netLogo bool) (any, error) {
	im, err := imageFrom(ctx, v, "import-a:pcolors")
	if err != nil {
		return nil, err
	}
	minX, maxX, minY, maxY := ctx.WorldBounds()
	pw := maxX - minX + 1
	ph := maxY - minY + 1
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
			ctx.SetPatchColor(px, py, int(r), int(g), int(b), netLogo)
		}
	}
	return nil, nil
}

func drawing(ctx ext.Context, args []any) (any, error) {
	im, err := imageFrom(ctx, args[0], "import-a:drawing")
	if err != nil {
		return nil, err
	}
	minX, maxX, minY, maxY := ctx.WorldBounds()
	ps := ctx.PatchSize()
	if ps < 1 {
		ps = 1
	}
	w := int(math.Round(float64(maxX-minX+1) * ps))
	h := int(math.Round(float64(maxY-minY+1) * ps))
	if w < 1 || h < 1 {
		return nil, fmt.Errorf("import-a:drawing found an empty view")
	}
	scaled, err := im.Scaled(w, h)
	if err != nil {
		return nil, err
	}
	if err := ctx.BlitDrawing(scaled.W, scaled.H, scaled.Pix, 0, 0); err != nil {
		return nil, err
	}
	return nil, nil
}

func world(ctx ext.Context, args []any) (any, error) {
	text, ok := ctx.AsString(args[0])
	if !ok {
		return nil, fmt.Errorf("import-a:world expected export-world text, got %s", ctx.TypeName(args[0]))
	}
	if err := ctx.ImportWorld(text); err != nil {
		return nil, err
	}
	return nil, nil
}

func imageFrom(ctx ext.Context, v any, prim string) (*bitmap.Image, error) {
	s, ok := ctx.AsString(v)
	if !ok {
		return nil, fmt.Errorf("%s expected image data, got %s", prim, ctx.TypeName(v))
	}
	raw, err := base64.StdEncoding.DecodeString(stripSpace(s))
	if err != nil {
		return nil, fmt.Errorf("%s: the image data is not base64", prim)
	}
	im, err := bitmap.Decode(raw)
	if err != nil {
		return nil, fmt.Errorf("%s: cannot decode the image: %s", prim, err.Error())
	}
	return im, nil
}

func stripSpace(s string) string {
	return strings.Map(func(r rune) rune {
		switch r {
		case ' ', '\n', '\r', '\t':
			return -1
		default:
			return r
		}
	}, s)
}
