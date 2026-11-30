// How far each extra inspector steps down and to the right, in pixels.
// The whole stack stays centered on the app.
export const inspectorStackStepPx = 16

// The variable list scrolls inside this. The title bar stays put.
export const inspectorMaxHeight = '70vh'

export function inspectorTitle(item: { title: string; dead: boolean }): string {
  const title = item.title.trim()
  return item.dead ? `${title} (dead)` : title
}

// The front popup is the one opened last. Escape closes that one.
export function topInspection<T>(items: readonly T[]): T | null {
  if (items.length === 0) return null
  return items[items.length - 1] ?? null
}

// Shift from the centered position. Index 0 is the back card. The
// offsets are balanced so the group stays in the middle of the app.
export function inspectorStackShift(index: number, count: number): { x: number; y: number } {
  const span = Math.max(0, count - 1) * inspectorStackStepPx
  return {
    x: index * inspectorStackStepPx - span / 2,
    y: index * inspectorStackStepPx - span / 2,
  }
}
