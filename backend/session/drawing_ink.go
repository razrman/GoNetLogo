package session

import (
	"encoding/base64"

	"gonetlogo/backend/graph/model"
	"gonetlogo/pkg/nl"
)

func applyDrawingInk(out *model.World, w *nl.World) {
	if out == nil || w == nil {
		return
	}
	pix, width, height := w.DrawingInk()
	if len(pix) == 0 {
		return
	}
	out.DrawingInk = base64.StdEncoding.EncodeToString(pix)
	out.DrawingInkWidth = width
	out.DrawingInkHeight = height
}
