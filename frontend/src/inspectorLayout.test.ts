import assert from 'node:assert/strict'
import { test } from 'node:test'
import {
  inspectorMaxHeight,
  inspectorStackShift,
  inspectorStackStepPx,
  inspectorTitle,
  topInspection,
} from './inspectorLayout.ts'

test('inspector titles name the turtle or the patch', () => {
  assert.equal(inspectorTitle({ title: 'turtle 0', dead: false }), 'turtle 0')
  assert.equal(inspectorTitle({ title: 'patch 3 -2', dead: false }), 'patch 3 -2')
  assert.equal(inspectorTitle({ title: 'patch 3 -2 1', dead: true }), 'patch 3 -2 1 (dead)')
})

test('escape closes the front popup and the stack stays centered', () => {
  assert.equal(inspectorMaxHeight, '70vh')
  assert.equal(inspectorStackStepPx, 16)
  const agents = ['turtle 0', 'patch 3 -2', 'turtle 4']
  assert.equal(topInspection(agents), 'turtle 4')
  assert.equal(topInspection([]), null)
  assert.deepEqual(inspectorStackShift(0, 1), { x: 0, y: 0 })
  assert.deepEqual(inspectorStackShift(0, 3), { x: -16, y: -16 })
  assert.deepEqual(inspectorStackShift(1, 3), { x: 0, y: 0 })
  assert.deepEqual(inspectorStackShift(2, 3), { x: 16, y: 16 })
})
