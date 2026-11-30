import { useEffect, useRef, type PointerEvent as ReactPointerEvent } from 'react'
import { assignBitmapSize, blitSource, softwareSurface, type SoftwareSurface } from './canvasSurface'
import { paintDrawingInk } from './drawingInk'
import { useViewInput } from './Inspector'
import { agentUnderPoint, clickNotDrag, clientToWorld, inspectorClickAction } from './mouse'
import type { TurtleShape, World } from './types'
import { beginPatchBlit, canvasTransform, view2dPose, worldToScreen, type View2DWorld } from './view2d'
import { wrapSegments2D } from './wrapSegment'

// Draw the patch grid, links, and turtles. NetLogo y grows upward and
// heading 0 points north, increasing clockwise. Patch colors arrive as
// one RGB image so a 100×100 world stays a single blit.
export function WorldCanvas({ world }: { world: World | null }) {
  const ref = useRef<HTMLCanvasElement>(null)
  const worldRef = useRef(world)
  worldRef.current = world
  const input = useViewInput()
  const press = useRef<{ x: number; y: number; button: number } | null>(null)
  const last = useRef({ x: 0, y: 0 })

  useEffect(() => {
    const canvas = ref.current
    if (!canvas) return
    let raf = 0
    let painted: World | null | undefined
    const paintLatest = () => {
      const latest = worldRef.current
      if (latest === painted) return
      draw(canvas, latest)
      painted = latest
    }
    const loop = () => {
      paintLatest()
      raf = requestAnimationFrame(loop)
    }
    raf = requestAnimationFrame(loop)
    const observer = new ResizeObserver(() => {
      painted = undefined
      paintLatest()
    })
    observer.observe(canvas)
    return () => {
      cancelAnimationFrame(raf)
      observer.disconnect()
    }
  }, [])

  const pointOf = (event: { clientX: number; clientY: number }) => {
    const canvas = ref.current
    const current = worldRef.current
    if (!canvas || !current || canvas.width === 0 || canvas.height === 0) return null
    const rect = canvas.getBoundingClientRect()
    const view: View2DWorld = {
      minPxcor: current.minPxcor,
      maxPxcor: current.maxPxcor,
      minPycor: current.minPycor,
      maxPycor: current.maxPycor,
      perspective: current.perspective,
      subject: current.subject,
      subjectX: current.subjectX,
      subjectY: current.subjectY,
      turtles: current.turtles,
    }
    const point = clientToWorld(event.clientX, event.clientY, rect, canvas.width, canvas.height, view)
    last.current = point
    return { point, current }
  }

  const onPointerDown = (event: ReactPointerEvent<HTMLCanvasElement>) => {
    if (!input) return
    event.currentTarget.setPointerCapture(event.pointerId)
    press.current = { x: event.clientX, y: event.clientY, button: event.button }
    if (event.button !== 0) return
    const hit = pointOf(event)
    if (!hit) return
    input.mouse({ kind: 'down', down: true, inside: true, x: hit.point.x, y: hit.point.y })
  }

  const overCanvas = (event: { clientX: number; clientY: number }) => {
    const canvas = ref.current
    if (!canvas) return false
    const rect = canvas.getBoundingClientRect()
    return event.clientX >= rect.left && event.clientX < rect.right && event.clientY >= rect.top && event.clientY < rect.bottom
  }

  const onPointerMove = (event: ReactPointerEvent<HTMLCanvasElement>) => {
    if (!input) return
    const hit = pointOf(event)
    if (!hit) return
    input.mouse({ kind: 'move', down: press.current?.button === 0, inside: overCanvas(event), x: hit.point.x, y: hit.point.y })
  }

  const onPointerUp = (event: ReactPointerEvent<HTMLCanvasElement>) => {
    const api = input
    const start = press.current
    press.current = null
    if (!api) return
    const hit = pointOf(event)
    const x = hit?.point.x ?? last.current.x
    const y = hit?.point.y ?? last.current.y
    const over = overCanvas(event)
    api.mouse({ kind: 'up', down: false, inside: over, x, y })
    if (!over || !hit || !start) return
    const action = inspectorClickAction('2d', start.button, !clickNotDrag(event.clientX - start.x, event.clientY - start.y))
    if (action === 'ignore') return
    const target = agentUnderPoint(x, y, hit.current.turtles, hit.current, hit.current.minPzcor ?? 0)
    if (target) api.inspect(target, action === 'separate')
  }

  const onContextMenu = (event: { preventDefault: () => void }) => {
    event.preventDefault()
  }

  const onPointerLeave = () => {
    if (!input || press.current) return
    input.mouse({ kind: 'leave', down: false, inside: false, x: last.current.x, y: last.current.y })
  }

  return (
    <canvas
      ref={ref}
      className="world"
      aria-label="World view"
      onPointerDown={onPointerDown}
      onPointerMove={onPointerMove}
      onPointerUp={onPointerUp}
      onPointerCancel={onPointerUp}
      onPointerLeave={onPointerLeave}
      onContextMenu={onContextMenu}
    />
  )
}

// Patch colors and the stamp layer are scratch bitmaps, not elements.
// A detached <canvas> is still an accelerated surface; while the plot
// widget reallocated its own bitmap every frame, Chrome would present
// this one inside the plot. softwareSurface keeps them off that pool.
let patchSurface: SoftwareSurface | null = null
let drawSurface: SoftwareSurface | null = null

function scratchSurface(slot: 'patch' | 'draw', width: number, height: number): SoftwareSurface | null {
  const current = slot === 'patch' ? patchSurface : drawSurface
  if (!current) {
    const created = softwareSurface(width, height)
    if (!created) return null
    if (slot === 'patch') patchSurface = created
    else drawSurface = created
    return created
  }
  assignBitmapSize(current.canvas, Math.max(1, width), Math.max(1, height))
  return current
}

function draw(canvas: HTMLCanvasElement, world: World | null) {
  const dpr = canvas.ownerDocument.defaultView?.devicePixelRatio || 1
  const rect = canvas.getBoundingClientRect()
  const w = Math.max(1, Math.floor(rect.width * dpr))
  const h = Math.max(1, Math.floor(rect.height * dpr))
  if (canvas.width !== w || canvas.height !== h) {
    canvas.width = w
    canvas.height = h
  }
  const ctx = canvas.getContext('2d')
  if (!ctx) return
  ctx.imageSmoothingEnabled = false
  ctx.fillStyle = '#0c0e0a'
  ctx.fillRect(0, 0, w, h)
  if (!world || world.width === 0 || world.height === 0) return

  // Square patches, letterboxed into the canvas. A wide world stays wide.
  // follow, ride, and watch keep that scale and move the center.
  const scale = Math.min(w / world.width, h / world.height)
  const pose = view2dPose(world)
  const screenOf = (x: number, y: number) => worldToScreen(x, y, pose, scale, w, h)
  const shapes = shapeMap(world)

  ctx.save()
  ctx.imageSmoothingEnabled = pose.rotation !== 0
  ctx.setTransform(...canvasTransform(pose, scale, w, h))
  // Map the y-down patch bitmap into y-up world space. A negative
  // drawImage height flips a second time under this transform and
  // draws burned patches away from the turtles that made them.
  const blit = beginPatchBlit(ctx, world)

  const rgb = decodeRGB(world.patchColors)
  const need = world.width * world.height * 3
  if (rgb && rgb.length === need) {
    const patch = scratchSurface('patch', world.width, world.height)
    const source = patch ? blitSource(canvas, patch.canvas) : null
    if (patch && source) {
      const img = patch.ctx.createImageData(world.width, world.height)
      const data = img.data
      for (let i = 0, j = 0; i < rgb.length; i += 3, j += 4) {
        data[j] = rgb[i]
        data[j + 1] = rgb[i + 1]
        data[j + 2] = rgb[i + 2]
        data[j + 3] = 255
      }
      patch.ctx.putImageData(img, 0, 0)
      ctx.drawImage(source, 0, 0, blit.w, blit.h)
    }
  }

  const marks = world.drawing ?? []
  const hasInk = Boolean(world.drawingInk)
  if (marks.length > 0 || hasInk) {
    const dw = world.width * scale
    const dh = world.height * scale
    const lw = Math.max(1, Math.round(dw))
    const lh = Math.max(1, Math.round(dh))
    const layer = scratchSurface('draw', lw, lh)
    const source = layer ? blitSource(canvas, layer.canvas) : null
    if (layer && source) {
      const lctx = layer.ctx as CanvasRenderingContext2D
      lctx.clearRect(0, 0, lw, lh)
      lctx.imageSmoothingEnabled = false
      if (hasInk) paintDrawingInk(lctx, world.drawingInk, world.drawingInkWidth, world.drawingInkHeight)
      if (marks.length > 0) drawDrawing(lctx, world, dw / world.width, shapes)
      ctx.drawImage(source, 0, 0, blit.w, blit.h)
    }
  }
  ctx.restore()

  ctx.lineWidth = Math.max(1, scale * 0.12)
  ctx.textBaseline = 'middle'
  ctx.font = `${Math.max(10, scale * 0.42)}px sans-serif`
  // Walls are the half-patch edges. Segments stay in order from end 1
  // to end 2, so an arrowhead on the last point would sit on end 2.
  const linkBounds = {
    x: { min: world.minPxcor - 0.5, max: world.maxPxcor + 0.5, wrap: world.wrapX },
    y: { min: world.minPycor - 0.5, max: world.maxPycor + 0.5, wrap: world.wrapY },
  }
  for (const link of world.links) {
    if (link.hidden) continue
    ctx.strokeStyle = rgbCss(link.r, link.g, link.b)
    const segs = wrapSegments2D({ x: link.x1, y: link.y1 }, { x: link.x2, y: link.y2 }, linkBounds)
    ctx.beginPath()
    for (const s of segs) {
      const a = screenOf(s.a.x, s.a.y)
      const b = screenOf(s.b.x, s.b.y)
      ctx.moveTo(a.x, a.y)
      ctx.lineTo(b.x, b.y)
    }
    ctx.stroke()
  }

  const turn = (pose.rotation * 180) / Math.PI
  for (const t of world.turtles) {
    if (t.hidden) continue
    const p = screenOf(t.x, t.y)
    drawAgent(ctx, p.x, p.y, t.size, t.heading - turn, t.shape, t.r, t.g, t.b, scale, shapes)
  }

  const labels = world.labels ?? []
  if (labels.length > 0) {
    const byWho = new Map<number, (typeof world.turtles)[number]>()
    for (const t of world.turtles) byWho.set(t.who, t)
    const fontPx = labelFontPx(scale, world.patchSize, world.labelFont)
    ctx.font = `${fontPx}px ui-sans-serif, system-ui, sans-serif`
    ctx.textAlign = 'left'
    ctx.textBaseline = 'alphabetic'
    for (const label of labels) {
      ctx.fillStyle = rgbCss(label.r, label.g, label.b)
      if (label.who != null) {
        const t = byWho.get(label.who)
        if (!t || t.hidden) continue
        const size = t.size || 1
        const p = screenOf(t.x + size * 0.5, t.y - size * 0.5)
        paintLabel(ctx, p.x, p.y, label.text, fontPx)
      } else if (label.px != null && label.py != null) {
        const p = screenOf(label.px + 0.5, label.py - 0.5)
        paintLabel(ctx, p.x, p.y, label.text, fontPx)
      } else if (label.lx != null && label.ly != null) {
        const p = screenOf(label.lx, label.ly)
        paintLabel(ctx, p.x, p.y, label.text, fontPx)
      }
    }
  }

  if (pose.spotlight) paintSpotlight(ctx, w / 2, h / 2, scale)

  // A 3D world is shown from above: the server projects each column to
  // its highest colored patch and sends turtles low to high. Say so, so
  // the flat picture is not mistaken for the whole world.
  const depth = world.depth ?? 1
  if (depth > 1) {
    const corner = screenOf(world.minPxcor - 0.5, world.maxPycor + 0.5)
    paintBadge(ctx, corner.x, corner.y, `3D · top-down view · ${depth} layers`, dpr)
  }
}

function paintSpotlight(ctx: CanvasRenderingContext2D, x: number, y: number, scale: number) {
  const g = ctx.createRadialGradient(x, y, scale * 1.4, x, y, scale * 7)
  g.addColorStop(0, 'rgba(0, 0, 0, 0)')
  g.addColorStop(1, 'rgba(0, 0, 0, 0.62)')
  ctx.fillStyle = g
  ctx.fillRect(0, 0, ctx.canvas.width, ctx.canvas.height)
}

function paintBadge(ctx: CanvasRenderingContext2D, x: number, y: number, text: string, dpr: number) {
  const fontPx = Math.round(11 * dpr)
  const pad = Math.round(4 * dpr)
  ctx.font = `${fontPx}px ui-sans-serif, system-ui, sans-serif`
  ctx.textAlign = 'left'
  ctx.textBaseline = 'top'
  const width = ctx.measureText(text).width
  ctx.fillStyle = 'rgba(0, 0, 0, 0.6)'
  ctx.fillRect(x + pad, y + pad, width + pad * 2, fontPx + pad * 2)
  ctx.fillStyle = '#e8e8e0'
  ctx.fillText(text, x + pad * 2, y + pad * 2)
}

function agentRadius(size: number, scale: number) {
  return Math.max(2, size * scale * 0.45)
}

const shapeBox = 300

function shapeMap(world: World) {
  const out = new Map<string, TurtleShape>()
  for (const sh of world.shapes ?? []) {
    out.set(sh.name.toLowerCase().trim(), sh)
  }
  return out
}

function labelFontPx(patchPx: number, patchSize: number, fontSize: number) {
  const font = fontSize > 0 ? fontSize : 10
  const size = patchSize > 0 ? patchSize : 13
  return (font * patchPx) / size
}

// NetLogo anchors a label at the bottom-right of the size box. The first
// line grows up and to the left. Later lines stay left-aligned with it.
function paintLabel(
  ctx: CanvasRenderingContext2D,
  ax: number,
  ay: number,
  text: string,
  fontPx: number,
) {
  const lines = text.split('\n')
  if (lines.length === 0 || (lines[0] === '' && lines.length === 1)) return
  const left = ax - ctx.measureText(lines[0]).width
  let baseline = ay - fontPx * 0.2
  for (const line of lines) {
    ctx.fillText(line, left, baseline)
    baseline += fontPx
  }
}

// drawAgent paints a library shape in the 300-box, or the old approximation
// when the library has no match. Heading is ignored when rotatable is false.
function drawAgent(
  ctx: CanvasRenderingContext2D,
  cx: number,
  cy: number,
  size: number,
  heading: number,
  shape: string,
  r: number,
  g: number,
  b: number,
  patchPx: number,
  shapes: Map<string, TurtleShape>,
) {
  const name = shape.toLowerCase().trim()
  const spec = shapes.get(name) ?? shapes.get('default')
  ctx.save()
  ctx.translate(cx, cy)
  if (!spec || spec.elements.length === 0) {
    ctx.rotate((heading * Math.PI) / 180)
    drawShape(ctx, shape, agentRadius(size || 1, patchPx), r, g, b)
    ctx.restore()
    return
  }
  if (spec.rotatable) ctx.rotate((heading * Math.PI) / 180)
  const scale = ((size || 1) * patchPx) / shapeBox
  ctx.lineWidth = 1
  ctx.lineJoin = 'miter'
  ctx.lineCap = 'butt'
  for (const el of spec.elements) {
    const css = el.marked ? rgbCss(r, g, b) : rgbCss(el.r, el.g, el.b)
    ctx.fillStyle = css
    ctx.strokeStyle = css
    if (el.kind === 'polygon') {
      traceShape(ctx, el.points ?? [], scale, true)
      if (el.filled) ctx.fill('evenodd')
      else ctx.stroke()
    } else if (el.kind === 'rectangle') {
      traceShape(ctx, [el.x, el.y, el.x + el.w, el.y, el.x + el.w, el.y + el.h, el.x, el.y + el.h], scale, true)
      if (el.filled) ctx.fill('evenodd')
      else ctx.stroke()
    } else if (el.kind === 'circle') {
      const rx = (Math.abs(el.w) / 2) * scale
      const ry = (Math.abs(el.h) / 2) * scale
      ctx.beginPath()
      ctx.ellipse((el.x + el.w / 2 - 150) * scale, (el.y + el.h / 2 - 150) * scale, Math.max(rx, 0.01), Math.max(ry, 0.01), 0, 0, Math.PI * 2)
      if (el.filled) ctx.fill()
      else ctx.stroke()
    } else if (el.kind === 'line') {
      traceShape(ctx, (el.points ?? []).slice(0, 4), scale, false)
      ctx.stroke()
    }
  }
  ctx.restore()
}

function traceShape(ctx: CanvasRenderingContext2D, flat: number[], scale: number, close: boolean) {
  if (flat.length < 4) return
  ctx.beginPath()
  for (let i = 0; i + 1 < flat.length; i += 2) {
    const x = (flat[i] - 150) * scale
    const y = (flat[i + 1] - 150) * scale
    if (i === 0) ctx.moveTo(x, y)
    else ctx.lineTo(x, y)
  }
  if (close) ctx.closePath()
}

// Shapes are drawn with heading 0 pointing up. The caller has already rotated.
function drawShape(
  ctx: CanvasRenderingContext2D,
  shape: string,
  rad: number,
  r: number,
  g: number,
  b: number,
) {
  const name = shape.toLowerCase().trim()
  ctx.fillStyle = rgbCss(r, g, b)
  ctx.strokeStyle = ctx.fillStyle
  if (name === 'circle') {
    fillDisk(ctx, 0, 0, rad)
    return
  }
  if (name === 'dot') {
    fillDisk(ctx, 0, 0, rad * 0.38)
    return
  }
  if (name === 'square') {
    ctx.fillRect(-rad, -rad, rad * 2, rad * 2)
    return
  }
  if (name === 'box') {
    drawBox(ctx, rad, r, g, b)
    return
  }
  if (name === 'person') {
    drawPerson(ctx, rad)
    return
  }
  if (name === 'face happy' || name === 'face-happy' || name === 'facehappy') {
    drawFace(ctx, rad, r, g, b)
    return
  }
  drawArrow(ctx, rad)
}

function drawDrawing(
  ctx: CanvasRenderingContext2D,
  world: World,
  ps: number,
  shapes: Map<string, TurtleShape>,
) {
  const xOf = (x: number) => (x - (world.minPxcor - 0.5)) * ps
  const yOf = (y: number) => (world.maxPycor + 0.5 - y) * ps
  for (const m of world.drawing ?? []) {
    ctx.save()
    if (m.pen) {
      if (m.erase) ctx.globalCompositeOperation = 'destination-out'
      ctx.strokeStyle = rgbCss(m.r, m.g, m.b)
      ctx.lineWidth = Math.max(1, m.size * ps * 0.55)
      ctx.lineCap = 'round'
      ctx.lineJoin = 'round'
      ctx.beginPath()
      ctx.moveTo(xOf(m.x), yOf(m.y))
      ctx.lineTo(xOf(m.x2), yOf(m.y2))
      ctx.stroke()
    } else {
      if (m.erase) ctx.globalCompositeOperation = 'destination-out'
      drawAgent(ctx, xOf(m.x), yOf(m.y), m.size, m.heading, m.shape, m.r, m.g, m.b, ps, shapes)
    }
    ctx.restore()
  }
}

function drawArrow(ctx: CanvasRenderingContext2D, rad: number) {
  ctx.beginPath()
  ctx.moveTo(0, -rad)
  ctx.lineTo(rad * 0.78, rad * 0.72)
  ctx.lineTo(-rad * 0.78, rad * 0.72)
  ctx.closePath()
  ctx.fill()
}

function drawPerson(ctx: CanvasRenderingContext2D, rad: number) {
  fillDisk(ctx, 0, -rad * 0.52, rad * 0.26)
  ctx.beginPath()
  ctx.moveTo(-rad * 0.2, -rad * 0.28)
  ctx.lineTo(rad * 0.2, -rad * 0.28)
  ctx.lineTo(rad * 0.16, rad * 0.18)
  ctx.lineTo(-rad * 0.16, rad * 0.18)
  ctx.closePath()
  ctx.fill()
  ctx.fillRect(-rad * 0.58, -rad * 0.24, rad * 1.16, rad * 0.18)
  ctx.beginPath()
  ctx.moveTo(-rad * 0.16, rad * 0.12)
  ctx.lineTo(-rad * 0.01, rad * 0.12)
  ctx.lineTo(-rad * 0.26, rad * 0.84)
  ctx.lineTo(-rad * 0.46, rad * 0.8)
  ctx.closePath()
  ctx.fill()
  ctx.beginPath()
  ctx.moveTo(rad * 0.01, rad * 0.12)
  ctx.lineTo(rad * 0.16, rad * 0.12)
  ctx.lineTo(rad * 0.46, rad * 0.8)
  ctx.lineTo(rad * 0.26, rad * 0.84)
  ctx.closePath()
  ctx.fill()
}

function drawBox(
  ctx: CanvasRenderingContext2D,
  rad: number,
  r: number,
  g: number,
  b: number,
) {
  ctx.fillStyle = rgbCss(r, g, b)
  ctx.beginPath()
  ctx.moveTo(-rad * 0.55, -rad * 0.15)
  ctx.lineTo(rad * 0.35, -rad * 0.15)
  ctx.lineTo(rad * 0.35, rad * 0.7)
  ctx.lineTo(-rad * 0.55, rad * 0.7)
  ctx.closePath()
  ctx.fill()
  ctx.fillStyle = rgbCss(mix(r, 255, 0.38), mix(g, 255, 0.38), mix(b, 255, 0.38))
  ctx.beginPath()
  ctx.moveTo(-rad * 0.55, -rad * 0.15)
  ctx.lineTo(-rad * 0.2, -rad * 0.7)
  ctx.lineTo(rad * 0.7, -rad * 0.7)
  ctx.lineTo(rad * 0.35, -rad * 0.15)
  ctx.closePath()
  ctx.fill()
  ctx.fillStyle = rgbCss(r * 0.68, g * 0.68, b * 0.68)
  ctx.beginPath()
  ctx.moveTo(rad * 0.35, -rad * 0.15)
  ctx.lineTo(rad * 0.7, -rad * 0.7)
  ctx.lineTo(rad * 0.7, rad * 0.15)
  ctx.lineTo(rad * 0.35, rad * 0.7)
  ctx.closePath()
  ctx.fill()
}

function drawFace(
  ctx: CanvasRenderingContext2D,
  rad: number,
  r: number,
  g: number,
  b: number,
) {
  fillDisk(ctx, 0, 0, rad)
  const ink = contrast(r, g, b)
  ctx.fillStyle = ink
  fillDisk(ctx, -rad * 0.32, -rad * 0.18, Math.max(1, rad * 0.12))
  fillDisk(ctx, rad * 0.32, -rad * 0.18, Math.max(1, rad * 0.12))
  ctx.strokeStyle = ink
  ctx.lineWidth = Math.max(1, rad * 0.1)
  ctx.beginPath()
  ctx.arc(0, rad * 0.12, rad * 0.42, Math.PI * 0.15, Math.PI * 0.85)
  ctx.stroke()
}

function fillDisk(ctx: CanvasRenderingContext2D, x: number, y: number, rad: number) {
  ctx.beginPath()
  ctx.arc(x, y, rad, 0, Math.PI * 2)
  ctx.fill()
}

function mix(c: number, toward: number, t: number) {
  return Math.round(c + (toward - c) * t)
}

function contrast(r: number, g: number, b: number) {
  const lum = 0.299 * r + 0.587 * g + 0.114 * b
  return lum > 150 ? 'rgb(20,20,20)' : 'rgb(255,255,255)'
}

function decodeRGB(b64: string): Uint8Array | null {
  if (!b64) return null
  try {
    const bin = atob(b64)
    const out = new Uint8Array(bin.length)
    for (let i = 0; i < bin.length; i++) out[i] = bin.charCodeAt(i)
    return out
  } catch {
    return null
  }
}

function rgbCss(r: number, g: number, b: number) {
  return `rgb(${r},${g},${b})`
}
