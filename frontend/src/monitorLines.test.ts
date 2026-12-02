import { monitorLines, monitorSwatch } from './monitorLines.ts'
import test from 'node:test'
import assert from 'node:assert/strict'

test('a track list keeps one row per line and a number stays one row', () => {
  const rows = monitorLines('orange  T1  VIOLIN  ch 1  12 notes\nyellow  T2  FLUTE  ch 2  4 notes')
  assert.deepEqual(rows, [
    'orange  T1  VIOLIN  ch 1  12 notes',
    'yellow  T2  FLUTE  ch 2  4 notes',
  ])
  assert.deepEqual(monitorLines('1.5'), ['1.5'])
  assert.deepEqual(monitorLines('(no song)'), ['(no song)'])
})

test('a color name at the start of a line is a swatch, and other text is not', () => {
  assert.equal(monitorSwatch('red  T0  ACOUSTIC GRAND PIANO  ch 0  3 notes'), 'rgb(215, 50, 41)')
  assert.equal(monitorSwatch('orange  T1  VIOLIN'), 'rgb(241, 106, 21)')
  assert.equal(monitorSwatch('1.5'), undefined)
  assert.equal(monitorSwatch('notes 3'), undefined)
  assert.equal(monitorSwatch('Red  T0'), undefined)
})
