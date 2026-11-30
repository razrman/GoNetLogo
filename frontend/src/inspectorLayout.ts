// The variable list scrolls inside this. The title bar stays put.
export const inspectorMaxHeight = '70vh'

// Space kept between a dragged popup and the window edge.
export const inspectorDragMarginPx = 8

export function inspectorTitle(item: { title: string; dead: boolean }): string {
  const title = item.title.trim()
  return item.dead ? `${title} (dead)` : title
}

// The front popup is the one opened last. Escape closes that one.
export function topInspection<T>(items: readonly T[]): T | null {
  if (items.length === 0) return null
  return items[items.length - 1] ?? null
}

export type InspectorOffset = { x: number; y: number }

// clampInspectorOffset keeps a centered popup inside the window.
// x and y are the drag from the center. A popup larger than the window
// stays centered.
export function clampInspectorOffset(
  offset: InspectorOffset,
  popup: { width: number; height: number },
  viewport: { width: number; height: number },
  margin = inspectorDragMarginPx,
): InspectorOffset {
  return {
    x: clampInspectorAxis(offset.x, popup.width, viewport.width, margin),
    y: clampInspectorAxis(offset.y, popup.height, viewport.height, margin),
  }
}

// The window that owns the view. A popped-out document has its own window;
// a docked view uses the page.
export function inspectorViewWindow<W>(host: { ownerDocument: { defaultView: W | null } } | null, fallback: W): W {
  return host?.ownerDocument.defaultView ?? fallback
}

// Drag limits. Inside a pop-out, that is the host element (the other
// window, or the floating panel). Otherwise it is the page.
export function inspectorViewport(
  host: { clientWidth: number; clientHeight: number } | null,
  view: { innerWidth: number; innerHeight: number },
): { width: number; height: number } {
  if (host && host.clientWidth > 0 && host.clientHeight > 0) {
    return { width: host.clientWidth, height: host.clientHeight }
  }
  return { width: view.innerWidth, height: view.innerHeight }
}

// Styles copied into a popped-out document. The main page already has
// these rules; the other window does not load the app stylesheet.
export const inspectorPopoutCss = `
#gonetlogo-inspectors {
  --ink: #1c1914;
  --muted: #6e675c;
  --ivory: #f4efe4;
  --ivory-2: #ebe4d4;
  --line: rgba(28, 25, 20, 0.14);
  position: fixed;
  inset: 0;
  z-index: 40;
  pointer-events: none;
}
#gonetlogo-inspectors .inspector { position: absolute; inset: 0; z-index: 30; pointer-events: none; }
.inspector-popup {
  position: absolute;
  left: 50%;
  top: 50%;
  display: flex;
  flex-direction: column;
  width: min(22rem, calc(100vw - 32px));
  pointer-events: auto;
  background: var(--ivory);
  color: var(--ink);
  border: 1px solid #2a2e24;
  border-radius: 0;
  box-shadow: 0 12px 40px rgba(0, 0, 0, 0.28);
  font-family: "Segoe UI", "Helvetica Neue", sans-serif;
}
.inspector-popup header {
  flex: 0 0 auto;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 8px 8px 8px 12px;
  border-bottom: 1px solid var(--line);
  background: #faf6ee;
  cursor: grab;
  touch-action: none;
  user-select: none;
}
.inspector-popup header:active { cursor: grabbing; }
.inspector-popup h2 {
  margin: 0;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: 0.95rem;
  font-weight: 600;
  line-height: 1.3;
}
.inspector-close {
  width: 28px;
  height: 28px;
  padding: 0;
  border: 0;
  border-radius: 0;
  background: transparent;
  color: var(--ink);
  font: 1.25rem/1 "Segoe UI", "Helvetica Neue", sans-serif;
  cursor: pointer;
}
.inspector-body { min-height: 0; overflow: auto; }
.inspector-popup table { width: 100%; border-collapse: collapse; font-size: 0.875rem; }
.inspector-popup th, .inspector-popup td {
  padding: 6px 12px;
  border-bottom: 1px solid var(--line);
  vertical-align: top;
}
.inspector-popup th { width: 42%; text-align: left; font-weight: 500; color: var(--muted); }
.inspector-popup td { text-align: right; font-variant-numeric: tabular-nums; overflow-wrap: anywhere; }
.inspector-popup tr:last-child th, .inspector-popup tr:last-child td { border-bottom: 0; }
.inspector-dead { margin: 0; padding: 12px; color: var(--muted); }
`

function clampInspectorAxis(offset: number, size: number, view: number, margin: number): number {
  const min = margin - view / 2 + size / 2
  const max = view / 2 - margin - size / 2
  if (!(min <= max)) return 0
  return Math.min(max, Math.max(min, offset))
}
