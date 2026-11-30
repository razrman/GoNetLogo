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

// True when the press is on the close control. A popped-out window has its
// own Element, so this does not use the page's instanceof check. A text
// node inside the button counts too.
export function isInspectorCloseTarget(target: EventTarget | null): boolean {
  let node: { closest?: (selector: string) => unknown; parentElement?: unknown } | null =
    target && typeof target === 'object' ? (target as { closest?: (selector: string) => unknown; parentElement?: unknown }) : null
  if (node && typeof node.closest !== 'function') {
    const parent = node.parentElement
    node = parent && typeof parent === 'object' ? (parent as { closest?: (selector: string) => unknown }) : null
  }
  return !!node && typeof node.closest === 'function' && node.closest('.inspector-close') != null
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
  container-type: inline-size;
  container-name: inspector;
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
.inspector-vars { font-size: 0.875rem; line-height: 1.35; }
.inspector-row { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); }
.inspector-row[data-n="1"] { grid-template-columns: minmax(0, 1fr); }
.inspector-row[data-n="2"] { grid-template-columns: repeat(2, minmax(0, 1fr)); }
@container inspector (max-width: 24rem) {
  .inspector-row[data-n="3"] { grid-template-columns: repeat(2, minmax(0, 1fr)); }
}
@container inspector (max-width: 16rem) {
  .inspector-row[data-n="2"],
  .inspector-row[data-n="3"] { grid-template-columns: minmax(0, 1fr); }
}
.inspector-pair {
  display: grid;
  grid-template-columns: auto minmax(0, 1fr);
  gap: 8px;
  align-items: center;
  padding: 6px 12px;
  border-bottom: 1px solid var(--line);
}
.inspector-name { color: var(--muted); font-weight: 500; }
.inspector-value {
  box-sizing: border-box;
  width: 100%;
  min-width: 0;
  margin: 0;
  padding: 2px 6px;
  border: 1px solid #000;
  border-radius: 0;
  background: #fff;
  color: #000;
  color-scheme: light;
  -webkit-text-fill-color: #000;
  font: 0.8125rem/1.3 ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
}
.inspector-row:last-child .inspector-pair { border-bottom: 0; }
.inspector-dead { margin: 0; padding: 12px; color: var(--muted); }
`

export type InspectorField = { name: string; value: string }

// Built-in variables that belong on one row, in this order. A missing
// member (pzcor on a 2D patch, for example) is left out.
const inspectorGroups: readonly (readonly string[])[] = [
  ['xcor', 'ycor', 'heading'],
  ['zcor', 'pitch', 'roll'],
  ['color', 'shape', 'size'],
  ['label', 'label-color'],
  ['hidden?', 'breed'],
  ['pen-size', 'pen-mode'],
  ['pxcor', 'pycor', 'pzcor'],
  ['pcolor', 'plabel', 'plabel-color'],
]

const inspectorGroupOf = new Map<string, readonly string[]>()
for (const group of inspectorGroups) {
  for (const name of group) inspectorGroupOf.set(name, group)
}

// groupInspectorVariables puts related variables on one row, at most
// three. Known groups stay together even when the list has them apart.
// Consecutive turtles-own or breed-own names that share a prefix or a
// suffix (energy-in / energy-out) share a row too. Anything else is alone.
export function groupInspectorVariables(variables: readonly InspectorField[]): InspectorField[][] {
  const byName = new Map(variables.map((field) => [field.name, field]))
  const used = new Set<string>()
  const rows: InspectorField[][] = []
  for (let i = 0; i < variables.length; i++) {
    const field = variables[i]
    if (!field || used.has(field.name)) continue
    const known = inspectorGroupOf.get(field.name)
    if (known) {
      const row = known.flatMap((name) => {
        const member = byName.get(name)
        if (!member || used.has(name)) return []
        used.add(name)
        return [member]
      })
      if (row.length > 0) rows.push(row)
      continue
    }
    const row = [field]
    used.add(field.name)
    for (let j = i + 1; j < variables.length && row.length < 3; j++) {
      const next = variables[j]
      if (!next || used.has(next.name) || inspectorGroupOf.has(next.name)) break
      if (!sharedOwnAffix(row.map((item) => item.name).concat(next.name))) break
      row.push(next)
      used.add(next.name)
      i = j
    }
    rows.push(row)
  }
  return rows
}

// Names such as energy-in and energy-out share the prefix "energy".
// in-energy and out-energy share the suffix "energy". A single word does not.
function sharedOwnAffix(names: readonly string[]): boolean {
  if (names.length < 2) return true
  const parts = names.map((name) => name.split('-'))
  if (parts.some((bits) => bits.length < 2 || bits.some((bit) => bit === ''))) return false
  const prefix = parts[0]?.[0]
  const suffix = parts[0]?.[parts[0].length - 1]
  const samePrefix = prefix !== '' && parts.every((bits) => bits[0] === prefix)
  const sameSuffix = suffix !== '' && parts.every((bits) => bits[bits.length - 1] === suffix)
  return samePrefix || sameSuffix
}

// A new popup sits this far from the one it was opened beside.
export const inspectorStackOffsetPx = 16

export type InspectorPopup = {
  id: number
  key: string
  offset: InspectorOffset
  z: number
}

export function inspectorAgentKey(item: {
  kind: string
  who?: number | null
  pxcor?: number | null
  pycor?: number | null
  pzcor?: number | null
}): string {
  if (item.kind === 'turtle') return `turtle:${item.who ?? 0}`
  return `patch:${item.pxcor ?? 0}:${item.pycor ?? 0}:${item.pzcor ?? 0}`
}

export type InspectorServerAgent = { key: string; focused: boolean }

export function focusedInspectorPopup(popups: readonly InspectorPopup[]): InspectorPopup | null {
  let front: InspectorPopup | null = null
  for (const popup of popups) {
    if (!front || popup.z >= front.z) front = popup
  }
  return front
}

// raiseInspectorPopup brings one popup to the front. The focused popup is
// the one Escape closes, and the one a left-click replaces.
export function raiseInspectorPopup(popups: readonly InspectorPopup[], key: string): InspectorPopup[] {
  const current = popups.find((popup) => popup.key === key)
  if (!current) return [...popups]
  const max = popups.reduce((highest, popup) => Math.max(highest, popup.z), 0)
  const fronts = popups.filter((popup) => popup.z === max)
  if (fronts.length === 1 && fronts[0]?.key === key) return [...popups]
  return popups.map((popup) => (popup.key === key ? { ...popup, z: max + 1 } : popup))
}

// reconcileInspectorPopups applies a server inspector list to the popups
// on screen. One agent disappearing and one appearing is a replace, so
// that window keeps its place. An added agent opens a new window, offset
// from the newest one. The focused agent is brought to the front.
export function reconcileInspectorPopups(
  previous: readonly InspectorPopup[],
  agents: readonly InspectorServerAgent[],
  nextId: number,
): { popups: InspectorPopup[]; nextId: number } {
  const serverKeys = new Set(agents.map((agent) => agent.key))
  const localKeys = new Set(previous.map((popup) => popup.key))
  const removed = previous.filter((popup) => !serverKeys.has(popup.key))
  const added = agents.filter((agent) => !localKeys.has(agent.key))

  let id = nextId
  let next: InspectorPopup[]
  if (removed.length === 1 && added.length === 1 && removed[0] && added[0]) {
    const slot = removed[0]
    const key = added[0].key
    next = previous.map((popup) => (popup.id === slot.id ? { ...popup, key } : popup))
  } else {
    next = previous.filter((popup) => serverKeys.has(popup.key))
    for (const agent of added) {
      const anchor = next.reduce<InspectorPopup | null>((latest, popup) => (!latest || popup.id > latest.id ? popup : latest), null)
      const offset = anchor
        ? { x: anchor.offset.x + inspectorStackOffsetPx, y: anchor.offset.y + inspectorStackOffsetPx }
        : { x: 0, y: 0 }
      const z = next.reduce((highest, popup) => Math.max(highest, popup.z), 0) + 1
      next = [...next, { id, key: agent.key, offset, z }]
      id += 1
    }
  }
  const focused = agents.find((agent) => agent.focused)?.key
  if (focused) next = raiseInspectorPopup(next, focused)
  return { popups: next, nextId: id }
}

function clampInspectorAxis(offset: number, size: number, view: number, margin: number): number {
  const min = margin - view / 2 + size / 2
  const max = view / 2 - margin - size / 2
  if (!(min <= max)) return 0
  return Math.min(max, Math.max(min, offset))
}
