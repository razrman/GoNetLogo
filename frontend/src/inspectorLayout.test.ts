import assert from 'node:assert/strict'
import { test } from 'node:test'
import {
  clampInspectorOffset,
  inspectorMaxHeight,
  inspectorPopoutCss,
  inspectorTitle,
  inspectorViewWindow,
  inspectorViewport,
  topInspection,
} from './inspectorLayout.ts'

test('inspector titles name the turtle or the patch', () => {
  assert.equal(inspectorTitle({ title: 'turtle 0', dead: false }), 'turtle 0')
  assert.equal(inspectorTitle({ title: 'patch 3 -2', dead: false }), 'patch 3 -2')
  assert.equal(inspectorTitle({ title: 'patch 3 -2 1', dead: true }), 'patch 3 -2 1 (dead)')
})

test('escape closes the one open popup', () => {
  assert.equal(inspectorMaxHeight, '70vh')
  assert.equal(topInspection(['turtle 0']), 'turtle 0')
  assert.equal(topInspection([]), null)
})

test('a popped-out view hosts the inspector in that window', () => {
  const main = { name: 'main' }
  const popped = { name: 'pop' }
  const host = { ownerDocument: { defaultView: popped }, clientWidth: 640, clientHeight: 480 }
  assert.equal(inspectorViewWindow(host, main), popped)
  assert.equal(inspectorViewWindow(null, main), main)
  assert.equal(inspectorViewWindow({ ownerDocument: { defaultView: null } }, main), main)
  assert.deepEqual(inspectorViewport(host, { innerWidth: 1400, innerHeight: 900 }), { width: 640, height: 480 })
  assert.deepEqual(inspectorViewport(null, { innerWidth: 1400, innerHeight: 900 }), { width: 1400, height: 900 })
  assert.match(inspectorPopoutCss, /#gonetlogo-inspectors/)
  assert.match(inspectorPopoutCss, /\.inspector-popup/)
  assert.match(inspectorPopoutCss, /border-radius: 0/)
})

test('a dragged popup stays inside the window and opens at the center', () => {
  const popup = { width: 200, height: 100 }
  const viewport = { width: 800, height: 600 }
  assert.deepEqual(clampInspectorOffset({ x: 0, y: 0 }, popup, viewport), { x: 0, y: 0 })
  assert.deepEqual(clampInspectorOffset({ x: 1000, y: -1000 }, popup, viewport), { x: 292, y: -242 })
  assert.deepEqual(clampInspectorOffset({ x: 40, y: -10 }, { width: 900, height: 700 }, viewport), { x: 0, y: 0 })
})
