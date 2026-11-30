import assert from 'node:assert/strict'
import { test } from 'node:test'
import {
  clampInspectorOffset,
  focusedInspectorPopup,
  groupInspectorVariables,
  inspectorMaxHeight,
  inspectorPopoutCss,
  inspectorStackOffsetPx,
  inspectorTitle,
  inspectorViewWindow,
  inspectorViewport,
  isInspectorCloseTarget,
  reconcileInspectorPopups,
  topInspection,
  type InspectorPopup,
} from './inspectorLayout.ts'
import { inspectorClickAction } from './mouse.ts'

test('inspector titles name the turtle or the patch', () => {
  assert.equal(inspectorTitle({ title: 'turtle 0', dead: false }), 'turtle 0')
  assert.equal(inspectorTitle({ title: 'patch 3 -2', dead: false }), 'patch 3 -2')
  assert.equal(inspectorTitle({ title: 'patch 3 -2 1', dead: true }), 'patch 3 -2 1 (dead)')
})

test('a press on the close control does not start a drag', () => {
  const close = { closest: (selector: string) => (selector === '.inspector-close' ? close : null) }
  const mark = { parentElement: close }
  const title = { closest: () => null }
  assert.equal(isInspectorCloseTarget(close), true)
  assert.equal(isInspectorCloseTarget(mark), true)
  assert.equal(isInspectorCloseTarget(title), false)
  assert.equal(isInspectorCloseTarget(null), false)
})

test('a right-click opens another inspector and a left-click replaces the focused one', () => {
  assert.equal(inspectorClickAction('2d', 0, false), 'replace')
  assert.equal(inspectorClickAction('2d', 2, false), 'separate')
  assert.equal(inspectorClickAction('2d', 2, true), 'ignore')
  assert.equal(inspectorClickAction('2d', 1, false), 'ignore')
  assert.equal(inspectorClickAction('3d', 2, true), 'ignore')
  assert.equal(inspectorClickAction('3d', 2, false), 'separate')
  assert.equal(inspectorClickAction('3d', 0, false), 'replace')
  assert.equal(inspectorClickAction('3d', 0, true), 'ignore')

  let nextId = 1
  let popups: InspectorPopup[] = []
  const apply = (agents: { key: string; focused: boolean }[]) => {
    const result = reconcileInspectorPopups(popups, agents, nextId)
    popups = result.popups
    nextId = result.nextId
  }
  apply([{ key: 'turtle:0', focused: true }])
  assert.equal(popups.length, 1)
  assert.equal(popups[0]?.key, 'turtle:0')
  assert.deepEqual(popups[0]?.offset, { x: 0, y: 0 })
  const firstId = popups[0]?.id

  apply([{ key: 'patch:3:-2:0', focused: true }])
  assert.equal(popups.length, 1)
  assert.equal(popups[0]?.id, firstId)
  assert.equal(popups[0]?.key, 'patch:3:-2:0')
  assert.deepEqual(popups[0]?.offset, { x: 0, y: 0 })

  apply([
    { key: 'patch:3:-2:0', focused: false },
    { key: 'turtle:1', focused: true },
  ])
  assert.equal(popups.length, 2)
  assert.equal(popups[0]?.id, firstId)
  assert.deepEqual(popups[1]?.offset, { x: inspectorStackOffsetPx, y: inspectorStackOffsetPx })
  assert.equal(focusedInspectorPopup(popups)?.key, 'turtle:1')
  const secondId = popups[1]?.id

  apply([
    { key: 'patch:3:-2:0', focused: false },
    { key: 'turtle:2', focused: true },
  ])
  assert.deepEqual(popups.map((popup) => popup.key), ['patch:3:-2:0', 'turtle:2'])
  assert.equal(popups[1]?.id, secondId)
  assert.deepEqual(popups[0]?.offset, { x: 0, y: 0 })
  assert.deepEqual(popups[1]?.offset, { x: inspectorStackOffsetPx, y: inspectorStackOffsetPx })

  apply([
    { key: 'patch:3:-2:0', focused: true },
    { key: 'turtle:2', focused: false },
  ])
  assert.equal(popups.length, 2)
  assert.equal(focusedInspectorPopup(popups)?.key, 'patch:3:-2:0')

  const newest = popups.reduce((latest, popup) => (popup.id > latest.id ? popup : latest))
  apply([
    { key: 'patch:3:-2:0', focused: false },
    { key: 'turtle:2', focused: false },
    { key: 'turtle:4', focused: true },
  ])
  const opened = focusedInspectorPopup(popups)
  assert.equal(opened?.key, 'turtle:4')
  assert.deepEqual(opened?.offset, {
    x: newest.offset.x + inspectorStackOffsetPx,
    y: newest.offset.y + inspectorStackOffsetPx,
  })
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
  assert.match(inspectorPopoutCss, /background: #fff/)
  assert.match(inspectorPopoutCss, /color: #000/)
})

test('related inspector variables share a row, up to three', () => {
  const turtle = groupInspectorVariables([
    { name: 'who', value: '0' },
    { name: 'color', value: 'blue' },
    { name: 'heading', value: '90' },
    { name: 'xcor', value: '1' },
    { name: 'ycor', value: '2' },
    { name: 'zcor', value: '3' },
    { name: 'pitch', value: '0' },
    { name: 'roll', value: '0' },
    { name: 'shape', value: 'default' },
    { name: 'label', value: '' },
    { name: 'label-color', value: '9.9' },
    { name: 'breed', value: 'turtles' },
    { name: 'hidden?', value: 'false' },
    { name: 'size', value: '1' },
    { name: 'pen-size', value: '1' },
    { name: 'pen-mode', value: 'up' },
    { name: 'energy-in', value: '1' },
    { name: 'energy-out', value: '2' },
    { name: 'age', value: '4' },
  ])
  const names = turtle.map((row) => row.map((field) => field.name))
  assert.deepEqual(names, [
    ['who'],
    ['color', 'shape', 'size'],
    ['xcor', 'ycor', 'heading'],
    ['zcor', 'pitch', 'roll'],
    ['label', 'label-color'],
    ['hidden?', 'breed'],
    ['pen-size', 'pen-mode'],
    ['energy-in', 'energy-out'],
    ['age'],
  ])
  const patch = groupInspectorVariables([
    { name: 'pxcor', value: '3' },
    { name: 'pycor', value: '-2' },
    { name: 'pzcor', value: '1' },
    { name: 'pcolor', value: '55' },
    { name: 'plabel', value: '' },
    { name: 'plabel-color', value: '9.9' },
    { name: 'moisture', value: '0' },
  ])
  assert.deepEqual(patch.map((row) => row.map((field) => field.name)), [
    ['pxcor', 'pycor', 'pzcor'],
    ['pcolor', 'plabel', 'plabel-color'],
    ['moisture'],
  ])
  const flat = groupInspectorVariables([
    { name: 'pxcor', value: '0' },
    { name: 'pycor', value: '0' },
    { name: 'pcolor', value: '0' },
  ])
  assert.deepEqual(flat.map((row) => row.map((field) => field.name)), [
    ['pxcor', 'pycor'],
    ['pcolor'],
  ])
  const split = groupInspectorVariables([
    { name: 'energy-in', value: '1' },
    { name: 'speed', value: '2' },
    { name: 'energy-out', value: '3' },
    { name: 'flow-a', value: '1' },
    { name: 'flow-b', value: '2' },
    { name: 'flow-c', value: '3' },
    { name: 'flow-d', value: '4' },
  ])
  assert.deepEqual(split.map((row) => row.map((field) => field.name)), [
    ['energy-in'],
    ['speed'],
    ['energy-out'],
    ['flow-a', 'flow-b', 'flow-c'],
    ['flow-d'],
  ])
})

test('a dragged popup stays inside the window and opens at the center', () => {
  const popup = { width: 200, height: 100 }
  const viewport = { width: 800, height: 600 }
  assert.deepEqual(clampInspectorOffset({ x: 0, y: 0 }, popup, viewport), { x: 0, y: 0 })
  assert.deepEqual(clampInspectorOffset({ x: 1000, y: -1000 }, popup, viewport), { x: 292, y: -242 })
  assert.deepEqual(clampInspectorOffset({ x: 40, y: -10 }, { width: 900, height: 700 }, viewport), { x: 0, y: 0 })
})
