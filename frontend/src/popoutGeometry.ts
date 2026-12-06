// The popped-out view remembers its screen rectangle. That rectangle is
// not the model's view widget: opening and closing it does not change
// the Widgets YAML.

export const popoutStorageKey = 'gonetlogo.view.popout'

export type PopoutRect = { x: number; y: number; width: number; height: number }

export type Letterbox = { x: number; y: number; width: number; height: number }

const minWidth = 240
const minHeight = 180

export function worldAspect(width: number, height: number) {
  if (!(width > 0) || !(height > 0)) return 1
  return width / height
}

// letterbox is the largest rectangle of the world's aspect that fits in
// the window. The leftover is empty margin, so a resize does not stretch
// the world.
export function letterbox(containerW: number, containerH: number, aspect: number): Letterbox {
  if (!(containerW > 0) || !(containerH > 0)) return { x: 0, y: 0, width: 0, height: 0 }
  const shape = aspect > 0 ? aspect : 1
  let width = containerW
  let height = width / shape
  if (height > containerH) {
    height = containerH
    width = height * shape
  }
  return {
    x: (containerW - width) / 2,
    y: (containerH - height) / 2,
    width,
    height,
  }
}

export function defaultPopoutRect(viewportW: number, viewportH: number): PopoutRect {
  const width = Math.round(Math.min(720, Math.max(minWidth, viewportW * 0.45)))
  const height = Math.round(Math.min(640, Math.max(minHeight, viewportH * 0.55)))
  return clampPopoutRect(
    { x: Math.max(0, viewportW - width - 32), y: 32, width, height },
    viewportW,
    viewportH,
  )
}

export function clampPopoutRect(rect: PopoutRect, viewportW: number, viewportH: number): PopoutRect {
  const limitW = Math.max(minWidth, viewportW)
  const limitH = Math.max(minHeight, viewportH)
  const width = clamp(rect.width, minWidth, limitW)
  const height = clamp(rect.height, minHeight, limitH)
  const x = clamp(rect.x, Math.min(0, viewportW - width), Math.max(0, viewportW - 80))
  const y = clamp(rect.y, 0, Math.max(0, viewportH - 40))
  return { x, y, width, height }
}

export function dragPopout(rect: PopoutRect, dx: number, dy: number, viewportW: number, viewportH: number): PopoutRect {
  return clampPopoutRect({ ...rect, x: rect.x + dx, y: rect.y + dy }, viewportW, viewportH)
}

export function resizePopout(rect: PopoutRect, dx: number, dy: number, viewportW: number, viewportH: number): PopoutRect {
  return clampPopoutRect({ ...rect, width: rect.width + dx, height: rect.height + dy }, viewportW, viewportH)
}

export function parsePopoutRect(raw: string | null): PopoutRect | null {
  if (!raw) return null
  try {
    const value = JSON.parse(raw) as Partial<PopoutRect>
    const rect = { x: value.x, y: value.y, width: value.width, height: value.height }
    if (![rect.x, rect.y, rect.width, rect.height].every((n) => typeof n === 'number' && Number.isFinite(n))) return null
    if ((rect.width ?? 0) < 80 || (rect.height ?? 0) < 80) return null
    return rect as PopoutRect
  } catch {
    return null
  }
}

export function readPopoutRect(): PopoutRect | null {
  try {
    return parsePopoutRect(localStorage.getItem(popoutStorageKey))
  } catch {
    return null
  }
}

export function writePopoutRect(rect: PopoutRect) {
  try {
    localStorage.setItem(popoutStorageKey, JSON.stringify(rect))
  } catch {
    // Private mode keeps the rectangle for this tab only.
  }
}

export function popupFeatures(rect: PopoutRect) {
  const x = Math.round(rect.x)
  const y = Math.round(rect.y)
  const width = Math.round(rect.width)
  const height = Math.round(rect.height)
  return `popup=yes,width=${width},height=${height},left=${x},top=${y}`
}

// A phone, or a narrow window, uses the floating panel. A separate
// browser window is easy to lose there, and many mobile browsers block it.
export function preferFloatingPopout(viewportWidth: number, coarsePointer: boolean) {
  return coarsePointer || !(viewportWidth >= 860)
}

function clamp(value: number, min: number, max: number) {
  if (!Number.isFinite(value)) return min
  return Math.min(max, Math.max(min, value))
}
