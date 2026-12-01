import assert from 'node:assert/strict'
import { test } from 'node:test'
import { modelLabel, modelOptions, modelSelectValue } from './modelList.ts'

const names = [
  'library/gonetlogotest/Bitmap Example.nlogox',
  'library/gonetlogotest/Another.nlogox',
  'fire.nlogo',
]

test('a featured path stays selected after the session reports the file name', () => {
  assert.equal(modelSelectValue(names, 'Bitmap Example.nlogox'), 'library/gonetlogotest/Bitmap Example.nlogox')
  assert.equal(modelSelectValue(names, 'fire.nlogo'), 'fire.nlogo')
  assert.deepEqual(modelOptions(names, 'Bitmap Example.nlogox'), names)
})

test('an unknown model is added, and a featured path is labeled by its file name', () => {
  assert.deepEqual(modelOptions(names, 'uploaded.nlogo'), ['uploaded.nlogo', ...names])
  assert.equal(modelLabel('library/gonetlogotest/Bitmap Example.nlogox'), 'Bitmap Example')
  assert.equal(modelLabel('fire.nlogo'), 'fire')
})
