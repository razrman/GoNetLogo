import assert from 'node:assert/strict'
import { test } from 'node:test'
import { view2dPose, worldToScreen, type View2DWorld } from './view2d.ts'
import {
  agentUnderPoint,
  clickNotDrag,
  clientToWorld,
  hitPlaneZ,
  mouseMoveIntervalMs,
  nearestScreenAgent,
  screenToWorld,
  shouldSendMouse,
} from './mouse.ts'

test('pointer coordinates use the same mapping as the 2D renderer', () => {
  const world: View2DWorld = {
    minPxcor: -5,
    maxPxcor: 5,
    minPycor: -4,
    maxPycor: 4,
    perspective: 'follow',
    subject: 1,
    turtles: [{ who: 1, x: 2, y: -1, heading: 90 }],
  }
  const pose = view2dPose(world)
  const scale = 8
  const width = 200
  const height = 160
  const screen = worldToScreen(2, -1, pose, scale, width, height)
  const back = screenToWorld(screen.x, screen.y, pose, scale, width, height)
  assert.ok(Math.abs(back.x - 2) < 1e-9)
  assert.ok(Math.abs(back.y - (-1)) < 1e-9)
  const patchesW = world.maxPxcor - world.minPxcor + 1
  const patchesH = world.maxPycor - world.minPycor + 1
  const fitted = Math.min(width / patchesW, height / patchesH)
  const corner = worldToScreen(-5, 4, view2dPose(world), fitted, width, height)
  const fromClient = clientToWorld(corner.x, corner.y, { left: 0, top: 0, width, height }, width, height, world)
  assert.ok(Math.abs(fromClient.x - (-5)) < 1e-6)
  assert.ok(Math.abs(fromClient.y - 4) < 1e-6)
})

test('moves are throttled and clicks are not drags', () => {
  assert.equal(mouseMoveIntervalMs, 50)
  assert.equal(shouldSendMouse('down', 1000, 990), true)
  assert.equal(shouldSendMouse('up', 1000, 1000), true)
  assert.equal(shouldSendMouse('move', 1030, 1000), false)
  assert.equal(shouldSendMouse('move', 1050, 1000), true)
  assert.equal(clickNotDrag(3, 4), true)
  assert.equal(clickNotDrag(6, 0), false)
})

test('a click hits the turtle on the patch, and a miss hits the patch', () => {
  const world = { minPxcor: -5, maxPxcor: 5, minPycor: -5, maxPycor: 5 }
  const turtles = [
    { who: 3, x: 1, y: 1, size: 1 },
    { who: 4, x: 1.2, y: 1, size: 1, hidden: true },
  ]
  assert.deepEqual(agentUnderPoint(1.1, 1.1, turtles, world), { kind: 'turtle', who: 3 })
  assert.deepEqual(agentUnderPoint(3.2, -1.6, turtles, world), { kind: 'patch', pxcor: 3, pycor: -2, pzcor: 0 })
  assert.equal(agentUnderPoint(20, 0, turtles, world), null)
  assert.equal(nearestScreenAgent(10, 10, [{ who: 7, sx: 12, sy: 11 }, { who: 8, sx: 40, sy: 40 }], 8), 7)
  assert.equal(nearestScreenAgent(0, 0, [{ who: 8, sx: 40, sy: 40 }], 8), null)
})

test('a 3D ray hits the horizontal plane in front of the camera', () => {
  const hit = hitPlaneZ(0, -10, 5, 0, 1, -0.5, 0)
  assert.ok(hit)
  assert.ok(Math.abs(hit.x - 0) < 1e-9)
  assert.ok(Math.abs(hit.y - 0) < 1e-9)
  assert.equal(hitPlaneZ(0, 0, 1, 1, 0, 0, 0), null)
  assert.equal(hitPlaneZ(0, 0, 0, 0, 0, -1, 1), null)
})
