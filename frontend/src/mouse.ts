import { canvasTransform, view2dPose, type View2DPose, type View2DWorld } from './view2d.ts'

// Moves are sent at most this often. Button changes are not delayed.
export const mouseMoveIntervalMs = 50

export type MouseKind = 'down' | 'up' | 'move' | 'leave'

export type MouseSample = {
  kind: MouseKind
  down: boolean
  inside: boolean
  x: number
  y: number
}

export type InspectTarget = {
  kind: 'turtle' | 'patch'
  who?: number
  pxcor?: number
  pycor?: number
  pzcor?: number
}

export function shouldSendMouse(kind: MouseKind, now: number, lastMoveSent: number, interval = mouseMoveIntervalMs): boolean {
  if (kind !== 'move') return true
  return now - lastMoveSent >= interval
}

// A click is a press and release that did not travel. Drawing drags are not clicks.
export function clickNotDrag(dx: number, dy: number, threshold = 5): boolean {
  return dx * dx + dy * dy <= threshold * threshold
}

export type InspectorClickAction = 'replace' | 'separate' | 'ignore'

// inspectorClickAction chooses what a pointer release does to the inspectors.
// A left click replaces the focused popup. A right click opens another one.
// A drag does neither: in the 3D view a right-drag pans the camera.
export function inspectorClickAction(view: '2d' | '3d', button: number, moved: boolean): InspectorClickAction {
  if (moved) return 'ignore'
  if (button === 2 && (view === '2d' || view === '3d')) return 'separate'
  if (button === 0) return 'replace'
  return 'ignore'
}

// screenToWorld is the inverse of worldToScreen. sx and sy are canvas pixels.
export function screenToWorld(
  sx: number,
  sy: number,
  pose: View2DPose,
  scale: number,
  width: number,
  height: number,
): { x: number; y: number } {
  const [a, b, c, d, e, f] = canvasTransform(pose, scale, width, height)
  const det = a * d - c * b
  if (!(scale > 0) || det === 0) return { x: pose.x, y: pose.y }
  const dx = sx - e
  const dy = sy - f
  return { x: (d * dx - c * dy) / det, y: (a * dy - b * dx) / det }
}

export type ClientRect = { left: number; top: number; width: number; height: number }

// clientToWorld maps a pointer into world coordinates using the same
// bitmap size and letterbox scale as the 2D renderer.
export function clientToWorld(
  clientX: number,
  clientY: number,
  rect: ClientRect,
  bitmapWidth: number,
  bitmapHeight: number,
  world: View2DWorld,
): { x: number; y: number } {
  const patchesW = world.maxPxcor - world.minPxcor + 1
  const patchesH = world.maxPycor - world.minPycor + 1
  const scale = patchesW > 0 && patchesH > 0 ? Math.min(bitmapWidth / patchesW, bitmapHeight / patchesH) : 0
  const sx = rect.width > 0 ? ((clientX - rect.left) / rect.width) * bitmapWidth : 0
  const sy = rect.height > 0 ? ((clientY - rect.top) / rect.height) * bitmapHeight : 0
  return screenToWorld(sx, sy, view2dPose(world), scale, bitmapWidth, bitmapHeight)
}

export function insidePatchGrid(
  x: number,
  y: number,
  world: { minPxcor: number; maxPxcor: number; minPycor: number; maxPycor: number },
): boolean {
  return x >= world.minPxcor - 0.5 && x < world.maxPxcor + 0.5 && y >= world.minPycor - 0.5 && y < world.maxPycor + 0.5
}

export function patchCorner(x: number, y: number): { pxcor: number; pycor: number } {
  return { pxcor: Math.floor(x + 0.5), pycor: Math.floor(y + 0.5) }
}

export type HitTurtle = { who: number; x: number; y: number; size: number; hidden?: boolean }

// agentUnderPoint picks the nearest turtle under the pointer, or the patch
// when no turtle covers it. A click in the letterbox margin is ignored.
export function agentUnderPoint(
  x: number,
  y: number,
  turtles: readonly HitTurtle[],
  world: { minPxcor: number; maxPxcor: number; minPycor: number; maxPycor: number },
  pzcor = 0,
): InspectTarget | null {
  if (!insidePatchGrid(x, y, world)) return null
  let best: { who: number; distance: number } | null = null
  for (const turtle of turtles) {
    if (turtle.hidden) continue
    const radius = Math.max((turtle.size > 0 ? turtle.size : 1) * 0.5, 0.5)
    const distance = Math.hypot(turtle.x - x, turtle.y - y)
    if (distance <= radius && (best == null || distance < best.distance)) {
      best = { who: turtle.who, distance }
    }
  }
  if (best) return { kind: 'turtle', who: best.who }
  const patch = patchCorner(x, y)
  return { kind: 'patch', pxcor: patch.pxcor, pycor: patch.pycor, pzcor }
}

export type ScreenAgent = { who: number; sx: number; sy: number }

// nearestScreenAgent is the turtle whose projected center is closest to
// the pointer, within radius canvas pixels.
export function nearestScreenAgent(px: number, py: number, agents: readonly ScreenAgent[], radius: number): number | null {
  let best: { who: number; distance: number } | null = null
  const limit = radius * radius
  for (const agent of agents) {
    const dx = agent.sx - px
    const dy = agent.sy - py
    const distance = dx * dx + dy * dy
    if (distance <= limit && (best == null || distance < best.distance)) best = { who: agent.who, distance }
  }
  return best ? best.who : null
}

// hitPlaneZ is where a ray crosses a constant-z plane. t < 0 is behind the camera.
export function hitPlaneZ(
  ox: number,
  oy: number,
  oz: number,
  dx: number,
  dy: number,
  dz: number,
  z: number,
): { x: number; y: number } | null {
  if (Math.abs(dz) < 1e-8) return null
  const t = (z - oz) / dz
  if (!(t >= 0)) return null
  return { x: ox + dx * t, y: oy + dy * t }
}
