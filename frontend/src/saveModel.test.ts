import assert from 'node:assert/strict'
import { test } from 'node:test'
import { saveNotice } from './saveModel.ts'

test('a save names the new file and lists companions that stayed behind', () => {
  assert.equal(saveNotice('Fire (1).nlogox', []), 'Saved Fire (1).nlogox in GoNetLogo Models')
  assert.equal(
    saveNotice('Fire (2).nlogox', ['beats/a.csv']),
    'Saved Fire (2).nlogox in GoNetLogo Models. Left beside the original model: beats/a.csv',
  )
})
