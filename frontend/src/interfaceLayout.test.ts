import assert from 'node:assert/strict'
import { test } from 'node:test'
import {
  arrangeOnLoadGrid,
  arrangeWidgetDocument,
  autoArrange,
  layoutForModel,
  geometryUsable,
  gridDotCenter,
  gridDotPaint,
  interfaceBreakpoint,
  layoutPaneWidth,
  layoutScale,
  layoutToggleChoice,
  parseGridSpacing,
  parseLayoutChoice,
  placeInterface,
  noteFontPx,
  readableFontPx,
  resolveLayout,
  snapBox,
  snapViewBox,
  snapWidgetYAML,
  viewOuterLength,
  type Box,
} from './interfaceLayout.ts'

const view: Box = { x: 280, y: 10, w: 312, h: 312 }
const setup: Box = { x: 16, y: 20, w: 94, h: 33 }
const slider: Box = { x: 16, y: 70, w: 234, h: 33 }

test('automatic layout follows the pane, and the toggle overrides it', () => {
  assert.equal(interfaceBreakpoint, 860)
  assert.equal(parseLayoutChoice(null), 'auto')
  assert.equal(parseLayoutChoice('nope'), 'auto')
  assert.equal(resolveLayout('auto', 1100, true, false), 'netlogo')
  assert.equal(resolveLayout('auto', 859, true, false), 'column')
  assert.equal(resolveLayout('netlogo', 400, true, false), 'netlogo')
  assert.equal(resolveLayout('column', 1400, true, false), 'column')
  assert.equal(resolveLayout('netlogo', 1400, false, false), 'column')
  assert.equal(layoutToggleChoice('netlogo', true), 'column')
  assert.equal(layoutToggleChoice('netlogo', false), 'netlogo')
  assert.equal(layoutToggleChoice('auto', false), 'auto')
  assert.equal(resolveLayout('auto', 1100, false, true), 'netlogo')
  assert.equal(layoutPaneWidth(1200, 700), 700)
  assert.equal(layoutPaneWidth(640, 1400), 640)
})

test('a model with no view box, or a huge one, is not placed on the canvas', () => {
  assert.equal(geometryUsable(null, [setup]), false)
  assert.equal(geometryUsable({ x: 0, y: 0, w: 0, h: 0 }, [setup]), false)
  assert.equal(geometryUsable({ ...view, w: 5000 }, [setup]), false)
  assert.equal(geometryUsable(view, [{ x: 50000, y: 0, w: 10, h: 10 }]), false)
  assert.equal(geometryUsable(view, [{ x: Number.NaN, y: 0, w: 10, h: 10 }]), false)
  // Overlap, and a widget just outside the view, still use the canvas.
  assert.equal(geometryUsable(view, [setup, setup, { x: -20, y: 400, w: 80, h: 30 }]), true)
})

test('the canvas keeps model positions and scales with the pane', () => {
  const placed = placeInterface(view, [slider, setup])
  assert.ok(placed.view)
  assert.equal(placed.width, 800)
  assert.equal(placed.height, 600)
  assert.equal(placed.originX, 0)
  assert.equal(placed.view!.x, view.x)
  assert.equal(placed.items[1]!.x - placed.items[0]!.x, setup.x - slider.x)
  assert.equal(placed.items[1]!.y - placed.items[0]!.y, setup.y - slider.y)
  assert.equal(placed.view!.w, view.w)
  assert.ok(placed.view!.x > placed.items[0]!.x)
  const flocking = placeInterface({ x: 0, y: 0, w: 256, h: 276 }, [{ x: 17, y: 268, w: 172, h: 33 }])
  assert.equal(flocking.width, 800)
  assert.equal(flocking.height, 600)
  assert.equal(flocking.view!.w, 256)
  assert.equal(flocking.view!.h, 276)
  const arranged3d = autoArrange({ x: 0, y: 0, w: 256, h: 276 }, [
    { kind: 'button', box: { x: 107, y: 67, w: 87, h: 33 } },
    { kind: 'slider', box: { x: 17, y: 268, w: 172, h: 33 } },
  ], 10)
  assert.ok(arranged3d.view.w <= 380 && arranged3d.view.h <= 520)
  assert.ok(arranged3d.view.x + arranged3d.view.w <= 800)
  assert.ok(arranged3d.view.y + arranged3d.view.h <= 600)
  const grown = placeInterface(view, [{ x: 760, y: 10, w: 80, h: 40 }])
  assert.equal(grown.width, 840)
  assert.equal(grown.height, 600)
  const negative = placeInterface({ x: 0, y: 0, w: 100, h: 100 }, [{ x: -30, y: 10, w: 20, h: 20 }])
  assert.equal(negative.originX, -30)
  assert.equal(negative.items[0]!.x, 0)
  const wide = layoutScale(placed.width, placed.height, placed.width * 2, placed.height * 3)
  assert.equal(wide, 2)
  const narrow = layoutScale(placed.width, placed.height, placed.width / 2, placed.height)
  assert.equal(narrow, 0.5)
  assert.equal(layoutScale(placed.width, placed.height, 0, 400), 0)
  assert.equal(readableFontPx(1), 13)
  assert.equal(readableFontPx(2), 18)
  assert.equal(readableFontPx(0.4), 12)
  assert.equal(noteFontPx(11, 1), 11)
  assert.equal(noteFontPx(11, 1.5), 16.5)
  assert.equal(noteFontPx(0, 2), 24)
})

test('snapping rounds positions and refuses to shrink a widget away', () => {
  assert.equal(parseGridSpacing(null), 10)
  assert.equal(parseGridSpacing('off'), 10)
  assert.equal(parseGridSpacing('0'), 0)
  assert.deepEqual(snapBox({ x: 16, y: 23, w: 33, h: 14 }, 10), { x: 20, y: 20, w: 30, h: 20 })
  assert.deepEqual(snapBox({ x: 16, y: 23, w: 33, h: 14 }, 0), { x: 16, y: 23, w: 33, h: 14 })
  assert.equal(snapBox({ x: 4, y: 0, w: 8, h: 8 }, 40).w, 40)
  const yaml = '- kind: button\n  x: 16\n  y: 23\n  width: 33\n  height: 14\n  minPxcor: 0\n'
  const snapped = snapWidgetYAML(yaml, 10)
  assert.match(snapped, /x: 20\n/)
  assert.match(snapped, /y: 20\n/)
  assert.match(snapped, /width: 30\n/)
  assert.match(snapped, /height: 20\n/)
  assert.match(snapped, /minPxcor: 0\n/)
  assert.equal(snapWidgetYAML(yaml, 0), yaml)
})

test('auto arrange packs controls on the grid without overlaps', () => {
  const widgets = [
    { kind: 'slider', box: { x: 400, y: 10, w: 180, h: 50 } },
    { kind: 'button', box: { x: 10, y: 10, w: 90, h: 34 } },
    { kind: 'button', box: { x: 10, y: 80, w: 90, h: 34 } },
    { kind: 'note', box: { x: 0, y: 0, w: 150, h: 40 } },
  ]
  const world = { x: 280, y: 10, w: 312, h: 312 }
  const arranged = autoArrange(world, widgets, 10)
  const boxes = [arranged.view, ...arranged.widgets]
  for (const box of boxes) {
    assert.equal(box.x % 10, 0)
    assert.equal(box.y % 10, 0)
    assert.equal(box.w % 10, 0)
    assert.equal(box.h % 10, 0)
    assert.ok(box.w >= 20 && box.h >= 20)
    assert.ok(box.x >= 0 && box.y >= 0)
    assert.ok(box.x + box.w <= 800)
    assert.ok(box.y + box.h <= 600)
  }
  const sliderBox = arranged.widgets[0]!
  const buttonBox = arranged.widgets[1]!
  assert.ok(buttonBox.y < sliderBox.y || buttonBox.x < sliderBox.x)
  assert.ok(arranged.view.x >= buttonBox.x + buttonBox.w)
  for (let i = 0; i < boxes.length; i++) {
    for (let j = i + 1; j < boxes.length; j++) {
      const a = boxes[i]!
      const b = boxes[j]!
      const hit = a.x < b.x + b.w && b.x < a.x + a.w && a.y < b.y + b.h && b.y < a.y + a.h
      assert.equal(hit, false)
    }
  }
  const doc = [
    '- kind: view',
    '  x: 280',
    '  y: 10',
    '  width: 312',
    '  height: 312',
    '- kind: slider',
    '  x: 400',
    '  y: 10',
    '  width: 180',
    '  height: 50',
    '- kind: button',
    '  x: 10',
    '  y: 10',
    '  width: 90',
    '  height: 34',
    '- kind: button',
    '  x: 10',
    '  y: 80',
    '  width: 90',
    '  height: 34',
    '- kind: note',
    '  x: 0',
    '  y: 0',
    '  width: 150',
    '  height: 40',
    '',
  ].join('\n')
  const written = arrangeWidgetDocument(doc, 10)
  assert.equal(written.error, null)
  assert.match(written.text, /kind: view[\s\S]*?width: \d+/)
  assert.doesNotMatch(written.text, /x: 400/)
})

function withoutBoxes(text: string) {
  return text.replace(/^([ \t]*)(x|y|width|height):[ \t]*.*$/gm, '$1$2: _')
}

test('arrange rewrites the edited document, not the one from model load', () => {
  const loaded = [
    '- kind: view',
    '  x: 280',
    '  y: 10',
    '  width: 312',
    '  height: 312',
    '  patchSize: 12',
    '  minPxcor: -12',
    '  maxPxcor: 12',
    '  minPycor: -12',
    '  maxPycor: 12',
    '- kind: button',
    '  display: setup',
    '  x: 16',
    '  y: 20',
    '  width: 94',
    '  height: 33',
    '- kind: slider',
    '  display: density',
    '  variable: density',
    '  min: 0',
    '  max: 100',
    '  value: 60',
    '  step: 1',
    '  x: 16',
    '  y: 70',
    '  width: 234',
    '  height: 33',
    '',
  ].join('\n')
  const edited = loaded
    .replace('display: setup\n', 'display: Setup world\n')
    .replace('min: 0\n', 'min: 5\n')
    .replace('max: 100\n', 'max: 80\n')
    .replace('x: 16\n', 'x: 40\n')
  const fromLoad = arrangeWidgetDocument(loaded, 10)
  const fromEdit = arrangeWidgetDocument(edited, 10)
  assert.equal(fromLoad.error, null)
  assert.equal(fromEdit.error, null)
  assert.match(fromLoad.text, /display: setup\n/)
  assert.match(fromLoad.text, /max: 100\n/)
  assert.match(fromEdit.text, /display: Setup world\n/)
  assert.match(fromEdit.text, /min: 5\n/)
  assert.match(fromEdit.text, /max: 80\n/)
  assert.doesNotMatch(fromEdit.text, /display: setup\n/)
  assert.doesNotMatch(fromEdit.text, /max: 100\n/)
  assert.equal(withoutBoxes(fromEdit.text), withoutBoxes(edited))
  assert.notEqual(fromEdit.text, edited)
})

test('arrange keeps an edited view size instead of the patch grid or the sheet cap', () => {
  const doc = [
    '- kind: view',
    '  x: 280',
    '  y: 10',
    '  width: 500',
    '  height: 420',
    '  patchSize: 12',
    '  minPxcor: -12',
    '  maxPxcor: 12',
    '  minPycor: -12',
    '  maxPycor: 12',
    '- kind: button',
    '  display: setup',
    '  x: 16',
    '  y: 20',
    '  width: 94',
    '  height: 33',
    '',
  ].join('\n')
  const written = arrangeWidgetDocument(doc, 10)
  assert.equal(written.error, null)
  assert.match(written.text, /width: 500\n/)
  assert.match(written.text, /height: 420\n/)
  assert.match(written.text, /patchSize: 12\n/)
  assert.doesNotMatch(written.text, /width: 380\n/)
  assert.doesNotMatch(written.text, /width: 300\n/)
  const smaller = arrangeWidgetDocument(doc.replace('width: 500', 'width: 200').replace('height: 420', 'height: 180'), 10)
  assert.match(smaller.text, /width: 200\n/)
  assert.match(smaller.text, /height: 180\n/)
})

test('the view box and the grid dots share one coordinate space', () => {
  // 25×25 patches at size 12, plus the 12px frame stored on the widget.
  assert.equal(viewOuterLength(312, 25, 12), 312)
  assert.equal(viewOuterLength(0, 25, 12), 300)
  // 25×25 patches at size 10, plus the 6×26 frame of a 3D view.
  assert.equal(viewOuterLength(256, 25, 10), 256)
  assert.equal(viewOuterLength(276, 25, 10), 276)
  const flat = snapViewBox({ x: 17, y: 11, w: 312, h: 312 }, 10, { patchesW: 25, patchesH: 25, patchSize: 12 })
  const solid = snapViewBox({ x: 3, y: 7, w: 256, h: 276 }, 10, { patchesW: 25, patchesH: 25, patchSize: 10 })
  for (const box of [flat, solid]) {
    assert.equal(box.x % 10, 0)
    assert.equal(box.y % 10, 0)
    assert.equal(box.w % 10, 0)
    assert.equal(box.h % 10, 0)
    assert.ok(box.w >= 80 && box.h >= 80)
  }
  assert.equal(flat.w, 310)
  assert.equal(solid.w, 260)
  assert.equal(solid.h, 280)
  const scale = 1.5
  const dots = gridDotPaint(0, 0, 10, scale)
  assert.ok(dots)
  const step = 10 * scale
  for (const box of [flat, solid]) {
    for (const edge of [box.x, box.x + box.w]) {
      const px = edge * scale
      assert.equal((px - gridDotCenter(dots!, 0, 'x')) % step, 0)
    }
    for (const edge of [box.y, box.y + box.h]) {
      const px = edge * scale
      assert.equal((px - gridDotCenter(dots!, 0, 'y')) % step, 0)
    }
  }
  const shifted = placeInterface({ x: 0, y: 0, w: 100, h: 100 }, [{ x: -30, y: 10, w: 20, h: 20 }])
  const moved = gridDotPaint(shifted.originX, shifted.originY, 10, 2)
  assert.ok(moved)
  // Model x = 0 is five pixels in from an origin of -30? origin is -30,
  // and 0 is three steps of 10 from -30. The dot for that line is the
  // sheet position of model coordinate 0.
  assert.equal(gridDotCenter(moved!, 3, 'x'), (0 - shifted.originX) * 2)
})

test('arrange reads the document, including an edit, and snaps the view', () => {
  const doc = [
    '- kind: view',
    '  x: 0',
    '  y: 0',
    '  width: 256',
    '  height: 276',
    '  patchSize: 10',
    '  minPxcor: -12',
    '  maxPxcor: 12',
    '  minPycor: -12',
    '  maxPycor: 12',
    '- kind: button',
    '  x: 40',
    '  y: 67',
    '  width: 87',
    '  height: 33',
    '',
  ].join('\n')
  const written = arrangeWidgetDocument(doc, 10)
  assert.equal(written.error, null)
  assert.match(written.text, /width: 260\n/)
  assert.match(written.text, /height: 280\n/)
  assert.doesNotMatch(written.text, /x: 40\n/)
  assert.match(written.text, /minPxcor: -12\n/)
})

function entryBox(text: string, kind: string) {
  const chunk = text.split('\n- ').find((entry) => entry.includes(`kind: ${kind}`)) ?? ''
  const num = (key: string) => {
    const match = new RegExp(`^\\s*${key}:\\s*(-?\\d+)`, 'm').exec(chunk)
    return match ? Number(match[1]) : 0
  }
  return { x: num('x'), y: num('y'), w: num('width'), h: num('height') }
}

test('a 3D load arranges at grid 10, and a 2D load or a later edit does not', () => {
  assert.equal(arrangeOnLoadGrid, 10)
  // Flocking 3D Alternate stores the view at the origin, on top of the controls.
  const flock = [
    '- kind: view',
    '  x: 0',
    '  y: 0',
    '  width: 256',
    '  height: 276',
    '  patchSize: 10',
    '  minPxcor: -12',
    '  maxPxcor: 12',
    '  minPycor: -12',
    '  maxPycor: 12',
    '  minPzcor: -12',
    '  maxPzcor: 12',
    '- kind: button',
    '  display: setup',
    '  x: 107',
    '  y: 67',
    '  width: 87',
    '  height: 33',
    '- kind: slider',
    '  display: population',
    '  variable: population',
    '  min: 0',
    '  max: 200',
    '  value: 60',
    '  x: 94',
    '  y: 32',
    '  width: 215',
    '  height: 33',
    '',
  ].join('\n')
  const loaded = layoutForModel(flock, true, 'load')
  assert.equal(loaded.error, null)
  assert.equal(loaded.arranged, true)
  assert.equal(loaded.text, arrangeWidgetDocument(flock, arrangeOnLoadGrid).text)
  const view = entryBox(loaded.text, 'view')
  const button = entryBox(loaded.text, 'button')
  assert.equal(view.w, 260)
  assert.equal(view.h, 280)
  assert.ok(view.x >= button.x + button.w)
  assert.match(loaded.text, /min: 0\n/)
  assert.match(loaded.text, /display: population\n/)
  assert.match(loaded.text, /minPzcor: -12\n/)
  const edited = loaded.text.replace('width: 260', 'width: 500').replace('min: 0', 'min: 5')
  const kept = layoutForModel(edited, true, 'edit')
  assert.equal(kept.arranged, false)
  assert.equal(kept.text, edited)
  assert.match(kept.text, /width: 500\n/)
  assert.match(kept.text, /min: 5\n/)

  // Some 2D models also store a widget on top of the view. Arrange would
  // move them; opening the model does not.
  const flat = [
    '- kind: view',
    '  x: 0',
    '  y: 0',
    '  width: 300',
    '  height: 300',
    '- kind: button',
    '  display: setup',
    '  x: 20',
    '  y: 20',
    '  width: 80',
    '  height: 40',
    '',
  ].join('\n')
  const twoD = layoutForModel(flat, false, 'load')
  assert.equal(twoD.arranged, false)
  assert.equal(twoD.text, flat)
  const moved = arrangeWidgetDocument(flat, arrangeOnLoadGrid)
  assert.equal(moved.error, null)
  assert.notEqual(moved.text, flat)
})
