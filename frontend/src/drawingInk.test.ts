import assert from 'node:assert/strict'
import { test } from 'node:test'
import { decodeInk } from './drawingInk.ts'

test('drawing ink decodes base64 RGBA and rejects junk', () => {
  const raw = String.fromCharCode(255, 0, 0, 255, 0, 0, 0, 0)
  const b64 = globalThis.btoa(raw)
  const bytes = decodeInk(b64)
  assert.ok(bytes)
  assert.deepEqual([...bytes], [255, 0, 0, 255, 0, 0, 0, 0])
  assert.equal(decodeInk(''), null)
  assert.equal(decodeInk('@@@'), null)
})
