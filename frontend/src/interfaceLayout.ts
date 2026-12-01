// The Interface tab places the view and the widgets on one canvas when
// the model stored positions. The canvas scales with its pane. A narrow
// pane, or a model with no usable box, keeps the column of widgets.

export const interfaceLayoutKey = 'gonetlogo.layout.interface'

// Below this width the automatic choice is the column. It matches the
// rest of the page's narrow layout.
export const interfaceBreakpoint = 860

export type LayoutChoice = 'auto' | 'netlogo' | 'column'
export type LayoutMode = 'netlogo' | 'column'

export type Box = { x: number; y: number; w: number; h: number }

export function parseLayoutChoice(raw: string | null): LayoutChoice {
  if (raw === 'netlogo' || raw === 'column') return raw
  return 'auto'
}

export function readLayoutChoice(): LayoutChoice {
  try {
    return parseLayoutChoice(localStorage.getItem(interfaceLayoutKey))
  } catch {
    return 'auto'
  }
}

export function writeLayoutChoice(choice: LayoutChoice) {
  try {
    localStorage.setItem(interfaceLayoutKey, choice)
  } catch {
    // Private mode keeps the choice for this tab only.
  }
}

// resolveLayout picks the canvas or the column. An unusable model stays
// in the column even when the user asked for the NetLogo layout. Until
// the first frame arrives, the automatic choice follows the pane width
// so the page does not flash the other layout.
// layoutPaneWidth is the width Auto compares with the breakpoint. A phone
// window and a narrow interface pane both count, so the column is used
// when either one is the smaller.
export function layoutPaneWidth(slotWidth: number, viewportWidth: number) {
  const slot = Number.isFinite(slotWidth) && slotWidth > 0 ? slotWidth : viewportWidth
  const viewport = Number.isFinite(viewportWidth) && viewportWidth > 0 ? viewportWidth : slot
  if (!Number.isFinite(slot) || slot <= 0) return viewport
  if (!Number.isFinite(viewport) || viewport <= 0) return slot
  return Math.min(slot, viewport)
}

// layoutToggleChoice is the button that should look selected. A model
// with no usable positions is shown as a column even when NetLogo is
// the stored choice, and the toggle follows that.
export function layoutToggleChoice(choice: LayoutChoice, forcedColumn: boolean): LayoutChoice {
  if (forcedColumn) return 'column'
  return choice
}

export function resolveLayout(
  choice: LayoutChoice,
  paneWidth: number,
  usable: boolean,
  pending: boolean,
): LayoutMode {
  if (!pending && !usable) return 'column'
  if (choice === 'column') return 'column'
  if (choice === 'netlogo') return 'netlogo'
  if (!Number.isFinite(paneWidth) || paneWidth < interfaceBreakpoint) return 'column'
  return 'netlogo'
}

function finiteBox(box: Box | null | undefined): box is Box {
  return !!box && [box.x, box.y, box.w, box.h].every((n) => Number.isFinite(n))
}

function positiveBox(box: Box | null | undefined): boolean {
  return finiteBox(box) && box.w > 0 && box.h > 0
}

// geometryUsable is false when the view has no box, a coordinate is not
// a number, or the interface is so large that scaling it would make the
// controls unreadably small. Overlap and a widget sitting just outside
// the view are still usable.
export function geometryUsable(view: Box | null, widgets: Box[]): boolean {
  if (!finiteBox(view) || view.w <= 0 || view.h <= 0) return false
  for (const widget of widgets) {
    if (!finiteBox(widget) || widget.w < 0 || widget.h < 0) return false
    if (Math.abs(widget.x) > 20000 || Math.abs(widget.y) > 20000) return false
  }
  const boxes = [view, ...widgets.filter(positiveBox)]
  let minX = Infinity
  let minY = Infinity
  let maxX = -Infinity
  let maxY = -Infinity
  for (const box of boxes) {
    minX = Math.min(minX, box.x)
    minY = Math.min(minY, box.y)
    maxX = Math.max(maxX, box.x + box.w)
    maxY = Math.max(maxY, box.y + box.h)
  }
  const width = maxX - minX
  const height = maxY - minY
  return width > 0 && height > 0 && width <= 4000 && height <= 4000
}

// The NetLogo layout is a virtual sheet of this many model pixels. It
// grows when a widget sits outside that rectangle, and the whole sheet
// then scales to the pane.
export const virtualSheetWidth = 800
export const virtualSheetHeight = 600

export const interfaceGridKey = 'gonetlogo.layout.grid'
export const gridChoices = [0, 5, 10, 20, 40] as const
export type GridSpacing = (typeof gridChoices)[number]

// A snapped widget is never thinner or shorter than this, in model pixels.
export const minWidgetSize = 20
export const minViewSize = 80

export function parseGridSpacing(raw: string | null): GridSpacing {
  if (raw == null || raw.trim() === '') return 10
  const n = Number(raw)
  if (n === 0 || n === 5 || n === 10 || n === 20 || n === 40) return n
  return 10
}

export function readGridSpacing(): GridSpacing {
  try {
    return parseGridSpacing(localStorage.getItem(interfaceGridKey))
  } catch {
    return 10
  }
}

export function writeGridSpacing(spacing: GridSpacing) {
  try {
    localStorage.setItem(interfaceGridKey, String(spacing))
  } catch {
    // Private mode keeps the spacing for this tab only.
  }
}

export type PlacedInterface = {
  width: number
  height: number
  originX: number
  originY: number
  view: Box | null
  items: (Box | null)[]
}

// placeInterface keeps model coordinates on an 800×600 sheet. A widget
// past that rectangle, or left of the origin, grows the sheet to the
// bounding box. A widget with no size is given a stand-in only when it
// sits near the other boxes. The result order matches the input.
export function placeInterface(view: Box | null, widgets: Box[]): PlacedInterface {
  const real: Box[] = []
  if (finiteBox(view) && positiveBox(view)) real.push(view)
  for (const widget of widgets) {
    if (positiveBox(widget)) real.push(widget)
  }
  let minX = 0
  let minY = 0
  let maxX = virtualSheetWidth
  let maxY = virtualSheetHeight
  for (const box of real) {
    minX = Math.min(minX, box.x)
    minY = Math.min(minY, box.y)
    maxX = Math.max(maxX, box.x + box.w)
    maxY = Math.max(maxY, box.y + box.h)
  }
  const near = (box: Box) =>
    box.x >= minX - 200 && box.x <= maxX + 200 && box.y >= minY - 200 && box.y <= maxY + 200
  const items = widgets.map((widget) => {
    if (positiveBox(widget)) return widget
    if (!finiteBox(widget) || !near(widget)) return null
    const filled = { x: widget.x, y: widget.y, w: widget.w > 0 ? widget.w : 160, h: widget.h > 0 ? widget.h : 40 }
    minX = Math.min(minX, filled.x)
    minY = Math.min(minY, filled.y)
    maxX = Math.max(maxX, filled.x + filled.w)
    maxY = Math.max(maxY, filled.y + filled.h)
    return filled
  })
  const shift = (box: Box): Box => ({ x: box.x - minX, y: box.y - minY, w: box.w, h: box.h })
  return {
    width: maxX - minX,
    height: maxY - minY,
    originX: minX,
    originY: minY,
    view: finiteBox(view) && positiveBox(view) ? shift(view) : null,
    items: items.map((box) => (box ? shift(box) : null)),
  }
}

export function snapToGrid(value: number, grid: number): number {
  if (!(grid > 0) || !Number.isFinite(value)) return value
  return Math.round(value / grid) * grid
}

export function snapSize(value: number, grid: number): number {
  if (!(grid > 0) || !Number.isFinite(value)) return value
  const snapped = Math.round(value / grid) * grid
  return Math.max(Math.max(minWidgetSize, grid), snapped)
}

export function snapBox(box: Box, grid: number): Box {
  if (!(grid > 0)) return { ...box }
  return {
    x: snapToGrid(box.x, grid),
    y: snapToGrid(box.y, grid),
    w: snapSize(box.w, grid),
    h: snapSize(box.h, grid),
  }
}

const boxKeys = ['x', 'y', 'width', 'height'] as const

// snapWidgetYAML rounds each entry's x, y, width, and height to the grid.
// Off leaves the text unchanged. Width and height stay at least minWidgetSize.
export function snapWidgetYAML(text: string, grid: number): string {
  if (!(grid > 0)) return text
  return text.replace(
    /^([ \t]*)(x|y|width|height):[ \t]*(-?\d+(?:\.\d+)?)[ \t]*$/gm,
    (line, indent: string, key: string, raw: string) => {
      const n = Number(raw)
      if (!Number.isFinite(n)) return line
      const next = key === 'x' || key === 'y' ? snapToGrid(n, grid) : snapSize(n, grid)
      return `${indent}${key}: ${next}`
    },
  )
}

const arrangeOrder = ['button', 'slider', 'switch', 'chooser', 'input', 'monitor', 'plot', 'output', 'note']

const arrangeDefaults: Record<string, [number, number]> = {
  button: [110, 40],
  slider: [180, 50],
  switch: [140, 40],
  chooser: [170, 50],
  input: [170, 40],
  monitor: [140, 50],
  plot: [240, 160],
  output: [240, 140],
  note: [160, 48],
}

export type ArrangeWidget = { kind: string; box: Box }

// autoArrange packs the view and widgets onto the 800×600 sheet without
// overlaps. Controls form columns on the left, in kind order. The view
// sits on the right, or along the top when the columns need the width.
// Widget sizes snap to the grid and are not shrunk below the minimum.
// The view's width and height stay as they are, snapped to the grid.
export function autoArrange(
  view: Box | null,
  widgets: ArrangeWidget[],
  grid: number,
  world?: { patchesW: number; patchesH: number; patchSize: number } | null,
): { view: Box; widgets: Box[] } {
  const gap = grid > 0 ? grid : 10
  const indexed = widgets.map((widget, index) => ({ widget, index }))
  const grouped = arrangeOrder.flatMap((kind) => indexed.filter((item) => item.widget.kind === kind))
  const rest = indexed.filter((item) => !arrangeOrder.includes(item.widget.kind))
  const sequence = [...grouped, ...rest]
  const sized = sequence.map((item) => sizeForArrange(item.widget.kind, item.widget.box, grid, 260, 200))
  // The view keeps the size from the document. It is not rewritten from
  // the patch grid and it is not capped to fit 800×600; the sheet grows.
  const viewSized = viewSizeForArrange(view ?? { x: 0, y: 0, w: 0, h: 0 }, grid, world)
  const right = tryRight(sized, viewSized, gap, grid)
  const placed = right ?? tryTop(sized, viewSized, gap, grid) ?? packOverflow(sized, viewSized, gap, grid)
  const widgetsOut = widgets.map(() => ({ x: 0, y: 0, w: 0, h: 0 }))
  sequence.forEach((item, index) => {
    widgetsOut[item.index] = placed.widgets[index]!
  })
  return { view: placed.view, widgets: widgetsOut }
}

function sizeForArrange(kind: string, box: Box, grid: number, maxW: number, maxH: number, world?: { patchesW: number; patchesH: number; patchSize: number } | null): Box {
  const fallback = kind === 'view' ? [300, 300] : (arrangeDefaults[kind] ?? [140, 40])
  const measured = kind === 'view' ? snapViewBox(box, 0, world) : box
  const w = measured.w > 0 ? measured.w : fallback[0]
  const h = measured.h > 0 ? measured.h : fallback[1]
  const capped = { x: 0, y: 0, w: Math.min(maxW, w), h: Math.min(maxH, h) }
  if (!(grid > 0)) {
    return { ...capped, w: Math.max(kind === 'view' ? minViewSize : minWidgetSize, capped.w), h: Math.max(kind === 'view' ? minViewSize : minWidgetSize, capped.h) }
  }
  const snapped = kind === 'view' ? snapViewBox(capped, grid, null) : snapBox(capped, grid)
  const floor = kind === 'view' ? Math.max(minViewSize, grid) : Math.max(minWidgetSize, grid)
  return { ...snapped, w: Math.max(floor, snapped.w), h: Math.max(floor, snapped.h) }
}

function tryRight(items: Box[], view: Box, gap: number, grid: number) {
  const viewX = snapToGrid(virtualSheetWidth - gap - view.w, grid)
  const viewY = snapToGrid(gap, grid)
  const packed = packColumns(items, gap, gap, viewX - gap, virtualSheetHeight - gap, gap, grid)
  if (!packed) return null
  const placedView = { x: viewX, y: viewY, w: view.w, h: view.h }
  if (placedView.x < gap || placedView.y + placedView.h > virtualSheetHeight) return null
  if (overlapsAny(placedView, packed)) return null
  return { view: placedView, widgets: packed }
}

function tryTop(items: Box[], view: Box, gap: number, grid: number) {
  const viewBox = { x: snapToGrid(gap, grid), y: snapToGrid(gap, grid), w: view.w, h: view.h }
  if (viewBox.x + viewBox.w > virtualSheetWidth || viewBox.y + viewBox.h > virtualSheetHeight) return null
  const top = viewBox.y + viewBox.h + gap
  const packed = packColumns(items, gap, top, virtualSheetWidth - gap, virtualSheetHeight - gap, gap, grid)
  if (!packed || overlapsAny(viewBox, packed)) return null
  return { view: viewBox, widgets: packed }
}

// viewSizeForArrange snaps the view's current width and height onto the
// grid. A missing side falls back to the patch grid. Snapping does not
// round a box that already covers the patches down below that grid, and
// it does not shrink an edited box to fit the sheet.
function viewSizeForArrange(box: Box, grid: number, world?: { patchesW: number; patchesH: number; patchSize: number } | null): Box {
  const content = (patches: number) => (world && patches > 0 && world.patchSize > 0 ? Math.round(patches * world.patchSize) : 0)
  const contentW = content(world?.patchesW ?? 0)
  const contentH = content(world?.patchesH ?? 0)
  const w = box.w > 0 ? box.w : (contentW > 0 ? contentW : 300)
  const h = box.h > 0 ? box.h : (contentH > 0 ? contentH : 300)
  const floor = grid > 0 ? Math.max(minViewSize, grid) : minViewSize
  const snapLen = (current: number, pixels: number) => {
    if (!(grid > 0)) return Math.max(floor, current)
    let snapped = snapSize(current, grid)
    if (current >= pixels && pixels > 0 && snapped < pixels) {
      snapped = Math.ceil(pixels / grid) * grid
    }
    return Math.max(floor, snapped)
  }
  return { x: box.x, y: box.y, w: snapLen(w, contentW), h: snapLen(h, contentH) }
}

function packOverflow(items: Box[], view: Box, gap: number, grid: number) {
  const packed = packColumns(items, gap, gap, Number.POSITIVE_INFINITY, virtualSheetHeight - gap, gap, grid) ?? []
  let right = gap
  for (const box of packed) right = Math.max(right, box.x + box.w)
  const viewBox = { x: snapToGrid(right + gap, grid), y: snapToGrid(gap, grid), w: view.w, h: view.h }
  return { view: viewBox, widgets: packed }
}

function packColumns(items: Box[], left: number, top: number, right: number, bottom: number, gap: number, grid: number): Box[] | null {
  const out: Box[] = []
  let x = snapToGrid(left, grid)
  let y = snapToGrid(top, grid)
  let colW = 0
  const startY = y
  for (const item of items) {
    if (out.length > 0 && y + item.h > bottom) {
      x = snapToGrid(x + colW + gap, grid)
      y = startY
      colW = 0
    }
    if (x + item.w > right || y + item.h > bottom) return null
    out.push({ x, y, w: item.w, h: item.h })
    y = snapToGrid(y + item.h + gap, grid)
    colW = Math.max(colW, item.w)
  }
  return out
}

function overlapsAny(box: Box, others: Box[]) {
  return others.some((other) => overlaps(box, other))
}

function overlaps(a: Box, b: Box) {
  return a.x < b.x + b.w && b.x < a.x + a.w && a.y < b.y + b.h && b.y < a.y + a.h
}

export function gridDotOffset(origin: number, grid: number, scale: number) {
  if (!(grid > 0) || !(scale > 0)) return 0
  const mod = ((origin % grid) + grid) % grid
  const delta = mod === 0 ? 0 : grid - mod
  return delta * scale
}

export type GridDots = { step: number; x: number; y: number }

// gridDotPaint places a dot on every grid line of the sheet. The dot is
// the center of its tile, so the tile itself starts half a step earlier.
// origin is the model coordinate at the sheet's left or top, the same
// origin placeInterface uses, and scale is the sheet's scale.
export function gridDotPaint(originX: number, originY: number, grid: number, scale: number): GridDots | null {
  if (!(grid > 0) || !(scale > 0)) return null
  const step = grid * scale
  return {
    step,
    x: gridDotOffset(originX, grid, scale) - step / 2,
    y: gridDotOffset(originY, grid, scale) - step / 2,
  }
}

// A dot center in CSS pixels. index 0 is the first grid line at or after
// the sheet origin.
export function gridDotCenter(dots: GridDots, index: number, axis: 'x' | 'y') {
  const start = axis === 'x' ? dots.x : dots.y
  return start + dots.step / 2 + index * dots.step
}

// viewOuterLength is the view rectangle in model pixels: the patch grid
// plus the frame or toolbar the model already stored around it. A missing
// box falls back to the patch grid. The frame is kept, not cropped.
export function viewOuterLength(stored: number, patches: number, patchSize: number): number {
  const worldPx = patches > 0 && patchSize > 0 ? Math.round(patches * patchSize) : 0
  if (stored > 0) return stored
  return worldPx
}

export function snapViewBox(box: Box, grid: number, world?: { patchesW: number; patchesH: number; patchSize: number } | null): Box {
  const outer = {
    x: box.x,
    y: box.y,
    w: viewOuterLength(box.w, world?.patchesW ?? 0, world?.patchSize ?? 0),
    h: viewOuterLength(box.h, world?.patchesH ?? 0, world?.patchSize ?? 0),
  }
  return snapBox(outer, grid)
}

function splitWidgetEntries(text: string): string[] {
  const lines = text.replace(/\r\n/g, '\n').split('\n')
  const entries: string[][] = []
  let current: string[] | null = null
  for (const line of lines) {
    if (/^-(\s|$)/.test(line)) {
      if (current) entries.push(current)
      current = [line]
    } else if (current) {
      current.push(line)
    }
  }
  if (current) entries.push(current)
  return entries.map((entry) => entry.join('\n'))
}

function writeBox(entry: string, box: Box) {
  const values = { x: box.x, y: box.y, width: box.w, height: box.h }
  let next = entry
  for (const key of boxKeys) {
    const line = new RegExp(`^([ \\t]*${key}:)[ \\t]*.*$`, 'm')
    if (line.test(next)) next = next.replace(line, `$1 ${values[key]}`)
    else next = next.replace(/\s*$/, `\n  ${key}: ${values[key]}\n`)
  }
  return next
}

function entryNumber(entry: string, key: string): number {
  const match = new RegExp(`^\\s*${key}:\\s*(-?\\d+(?:\\.\\d+)?)\\s*$`, 'm').exec(entry)
  if (!match) return 0
  const n = Number(match[1])
  return Number.isFinite(n) ? n : 0
}

function entryKind(entry: string): string {
  const match = /^\s*-?\s*kind:\s*([A-Za-z0-9_-]+)/m.exec(entry)
  return match?.[1] ?? ''
}

function entryBox(entry: string): Box {
  return {
    x: entryNumber(entry, 'x'),
    y: entryNumber(entry, 'y'),
    w: entryNumber(entry, 'width'),
    h: entryNumber(entry, 'height'),
  }
}

// The widget width already includes the border or 3D toolbar. Patch
// counts are only the fallback when that width was not stored.
function viewMeasure(entry: string): { patchesW: number; patchesH: number; patchSize: number } | null {
  const patch = entryNumber(entry, 'patchSize')
  const minX = entryNumber(entry, 'minPxcor')
  const maxX = entryNumber(entry, 'maxPxcor')
  const minY = entryNumber(entry, 'minPycor')
  const maxY = entryNumber(entry, 'maxPycor')
  if (!(patch > 0) || maxX < minX || maxY < minY) return null
  return { patchesW: maxX - minX + 1, patchesH: maxY - minY + 1, patchSize: patch }
}

// A 3D model is arranged once, when it is loaded, at this grid. That is
// the same layout as clicking Arrange with the grid set to 10.
export const arrangeOnLoadGrid = 10

export type LayoutMoment = 'load' | 'edit'

// layoutForModel decides whether a document is arranged. A 3D model load
// uses Arrange at grid 10. A 2D load is left as the file stored it, and
// an edit of the widgets or the view is never arranged here, so a change
// made after the load stays.
export function layoutForModel(
  text: string,
  is3D: boolean,
  moment: LayoutMoment,
): { text: string; arranged: boolean; error: string | null } {
  if (moment !== 'load' || !is3D) return { text, arranged: false, error: null }
  const written = arrangeWidgetDocument(text, arrangeOnLoadGrid)
  if (written.error) return { text, arranged: false, error: written.error }
  return { text: written.text, arranged: true, error: null }
}

// arrangeWidgetDocument rewrites boxes from the document itself. The
// screen's widget list is not consulted, so a stale frame cannot put
// the old positions back. The view entry is kind: view.
export function arrangeWidgetDocument(text: string, grid: number): { text: string; error: string | null } {
  const entries = splitWidgetEntries(text)
  const viewAt = entries.findIndex((entry) => /^-\s+kind:\s*view\b/m.test(entry))
  if (viewAt < 0) return { text, error: 'the document has no view' }
  const viewEntry = entries[viewAt] ?? ''
  const widgets = entries.flatMap((entry, index) => {
    if (index === viewAt) return []
    return [{ kind: entryKind(entry), box: entryBox(entry) }]
  })
  const arranged = autoArrange(entryBox(viewEntry), widgets, grid, viewMeasure(viewEntry))
  let widgetIndex = 0
  const next = entries.map((entry, index) => {
    if (index === viewAt) return writeBox(entry, snapViewBox(arranged.view, grid, null))
    const box = arranged.widgets[widgetIndex++]
    return box ? writeBox(entry, snapBox(box, grid)) : entry
  })
  return { text: next.join('\n'), error: null }
}

// layoutScale fits the model's box in the pane and keeps the aspect
// ratio. It grows and shrinks with the pane. Zero means the pane has
// not been measured yet.
export function layoutScale(contentW: number, contentH: number, availW: number, availH: number): number {
  if (!(contentW > 0) || !(contentH > 0) || !(availW > 0) || !(availH > 0)) return 0
  return Math.min(availW / contentW, availH / contentH)
}

// readableFontPx tracks the scale and stays in a range that can be read
// inside a widget. The boxes themselves use the full scale.
// noteFontPx is the note's own point size, scaled with the canvas.
// NetLogo sizes the text box for that font, so the text fits the box.
export function noteFontPx(fontSize: number, scale: number): number {
  const base = fontSize > 0 ? fontSize : 12
  const factor = Number.isFinite(scale) && scale > 0 ? scale : 1
  return base * factor
}

export function readableFontPx(scale: number): number {
  if (!Number.isFinite(scale) || scale <= 0) return 12
  return Math.round(Math.min(18, Math.max(12, 13 * scale)))
}
