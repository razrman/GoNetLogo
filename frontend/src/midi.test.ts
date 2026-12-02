import assert from 'node:assert/strict'
import { test } from 'node:test'
import {
  DEFAULT_MIDI_BASE,
  FALLBACK_FILES,
  encodePathSegment,
  filesFor,
  manifestURL,
  midiBase,
  midiFileURL,
  parseManifest,
  resolveMidiBase,
} from './midi.ts'

const n64 = 'Anders Enger Jensen - N64 Love (160 BPM D-maj).mid'

test('the MIDI base follows VITE_MIDI_BASE the way the soundfont base does', () => {
  assert.equal(midiBase(), resolveMidiBase(undefined))
  assert.equal(resolveMidiBase(undefined), DEFAULT_MIDI_BASE)
  assert.equal(resolveMidiBase(''), DEFAULT_MIDI_BASE)
  assert.equal(resolveMidiBase('   '), DEFAULT_MIDI_BASE)
  assert.equal(resolveMidiBase('http://127.0.0.1:9/midi'), 'http://127.0.0.1:9/midi/')
  assert.equal(resolveMidiBase('http://127.0.0.1:9/midi/'), 'http://127.0.0.1:9/midi/')
})

test('file names are percent-encoded, including spaces and parentheses', () => {
  assert.equal(
    encodePathSegment(n64),
    'Anders%20Enger%20Jensen%20-%20N64%20Love%20%28160%20BPM%20D-maj%29.mid',
  )
  assert.equal(
    midiFileURL('midifiles', n64, DEFAULT_MIDI_BASE),
    `${DEFAULT_MIDI_BASE}midifiles/Anders%20Enger%20Jensen%20-%20N64%20Love%20%28160%20BPM%20D-maj%29.mid`,
  )
  assert.equal(
    midiFileURL('pianorolls', 'Dardanella - R23-8.mid', DEFAULT_MIDI_BASE),
    `${DEFAULT_MIDI_BASE}pianorolls/Dardanella%20-%20R23-8.mid`,
  )
  assert.equal(manifestURL('pianorolls', DEFAULT_MIDI_BASE), `${DEFAULT_MIDI_BASE}pianorolls/manifest.json`)
})

test('a manifest replaces the fallback list, and a missing one does not', () => {
  assert.deepEqual(filesFor('pianorolls', null), [...FALLBACK_FILES.pianorolls])
  assert.deepEqual(filesFor('midifiles', 'not json'), [...FALLBACK_FILES.midifiles])
  assert.equal(filesFor('other', null), null)
  assert.deepEqual(filesFor('pianorolls', '{"files":["Dusty.mid","New.mid"]}'), ['Dusty.mid', 'New.mid'])
  assert.deepEqual(parseManifest('["One.mid"]'), ['One.mid'])
  assert.equal(parseManifest('{"files":["../x.mid"]}'), null)
  assert.deepEqual(parseManifest('{"files":[]}'), [])
  assert.deepEqual(filesFor('pianorolls', '{"files":[]}'), [...FALLBACK_FILES.pianorolls])
})
