import assert from 'node:assert/strict'
import { test } from 'node:test'
import { libraryEntryLabel, libraryTitle, showLibraryPath } from './libraryLabels.ts'

test('the models root names both collections', () => {
  assert.equal(libraryTitle(''), 'Models')
  assert.equal(libraryTitle('library'), 'Models Library')
  assert.equal(libraryTitle('gnl'), 'GoNetLogo Models')
  assert.equal(libraryEntryLabel({ name: 'library', path: 'library', directory: true }), 'Models Library')
  assert.equal(libraryEntryLabel({ name: 'gnl', path: 'gnl', directory: true }), 'GoNetLogo Models')
  assert.equal(showLibraryPath(''), false)
  assert.equal(showLibraryPath('library'), false)
  assert.equal(showLibraryPath('gnl'), false)
})

test('nested folders keep their path and file names drop the model extension', () => {
  assert.equal(libraryTitle('library/Sample Models/Art'), 'Sample Models/Art')
  assert.equal(libraryTitle('gnl/Code Examples/Extensions Examples/sound'), 'Code Examples/Extensions Examples/sound')
  assert.equal(showLibraryPath('gnl/gonetlogotest'), true)
  assert.equal(
    libraryEntryLabel({
      name: 'Beatbox.nlogox',
      path: 'gnl/Code Examples/Extensions Examples/sound/Beatbox.nlogox',
      directory: false,
    }),
    'Beatbox',
  )
  assert.equal(
    libraryEntryLabel({ name: 'gonetlogotest', path: 'gnl/gonetlogotest', directory: true }),
    'gonetlogotest/',
  )
})
