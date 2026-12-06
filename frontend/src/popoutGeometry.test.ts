import assert from 'node:assert/strict'
import { test } from 'node:test'
import {
  clampPopoutRect,
  defaultPopoutRect,
  dragPopout,
  letterbox,
  parsePopoutRect,
  popupFeatures,
  preferFloatingPopout,
  resizePopout,
  worldAspect,
} from './popoutGeometry.ts'

test('a popped-out view letterboxes the world and does not stretch it', () => {
  assert.equal(worldAspect(25, 25), 1)
  assert.equal(worldAspect(40, 20), 2)
  const square = letterbox(800, 400, 1)
  assert.equal(square.width, 400)
  assert.equal(square.height, 400)
  assert.equal(square.x, 200)
  assert.equal(square.y, 0)
  const wide = letterbox(400, 400, 2)
  assert.equal(wide.width, 400)
  assert.equal(wide.height, 200)
  assert.equal(wide.y, 100)
  const empty = letterbox(0, 400, 1)
  assert.equal(empty.width, 0)
})

test('the remembered window stays on screen and is not a model coordinate', () => {
  const stored = defaultPopoutRect(1400, 900)
  assert.ok(stored.width >= 240 && stored.height >= 180)
  assert.ok(stored.x >= 0 && stored.y >= 0)
  assert.ok(stored.x + 80 <= 1400)
  const clamped = clampPopoutRect({ x: -400, y: 5000, width: 20, height: 9000 }, 1000, 800)
  assert.equal(clamped.width, 240)
  assert.ok(clamped.height <= 800)
  assert.ok(clamped.y <= 760)
  const moved = dragPopout(stored, 30, -10, 1400, 900)
  assert.equal(moved.width, stored.width)
  assert.equal(moved.x, stored.x + 30)
  const grown = resizePopout({ x: 10, y: 10, width: 300, height: 200 }, 50, 40, 1400, 900)
  assert.equal(grown.width, 350)
  assert.equal(grown.height, 240)
  assert.equal(parsePopoutRect(null), null)
  assert.equal(parsePopoutRect('nope'), null)
  assert.deepEqual(parsePopoutRect('{"x":4,"y":8,"width":320,"height":240}'), { x: 4, y: 8, width: 320, height: 240 })
  assert.match(popupFeatures({ x: 12.2, y: 8, width: 400, height: 300 }), /width=400/)
  assert.match(popupFeatures({ x: 12.2, y: 8, width: 400, height: 300 }), /left=12/)
})

test('a narrow window or a coarse pointer uses the floating panel', () => {
  assert.equal(preferFloatingPopout(1200, false), false)
  assert.equal(preferFloatingPopout(859, false), true)
  assert.equal(preferFloatingPopout(1200, true), true)
})
