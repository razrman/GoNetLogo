// bitmap:copy-to-drawing arrives as base64 RGBA. The view paints it under
// pen strokes, scaled to the current canvas.

export function decodeInk(b64: string | undefined): Uint8Array | null {
  if (!b64) return null
  try {
    const raw = globalThis.atob(b64)
    const out = new Uint8Array(raw.length)
    for (let i = 0; i < raw.length; i++) out[i] = raw.charCodeAt(i)
    return out
  } catch {
    return null
  }
}

export function paintDrawingInk(
  ctx: CanvasRenderingContext2D,
  b64: string | undefined,
  width: number | undefined,
  height: number | undefined,
): void {
  if (!b64 || !width || !height) return
  const bytes = decodeInk(b64)
  if (!bytes || bytes.length !== width * height * 4) return
  const off = document.createElement('canvas')
  off.width = width
  off.height = height
  const octx = off.getContext('2d')
  if (!octx) return
  const img = octx.createImageData(width, height)
  img.data.set(bytes)
  octx.putImageData(img, 0, 0)
  ctx.drawImage(off, 0, 0, ctx.canvas.width, ctx.canvas.height)
}
