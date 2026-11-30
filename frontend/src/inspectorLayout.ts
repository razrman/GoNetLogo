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

function clampInspectorAxis(offset: number, size: number, view: number, margin: number): number {
  const min = margin - view / 2 + size / 2
  const max = view / 2 - margin - size / 2
  if (!(min <= max)) return 0
  return Math.min(max, Math.max(min, offset))
}
