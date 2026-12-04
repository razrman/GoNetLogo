import assert from 'node:assert/strict'
import { test } from 'node:test'
import {
  DEFAULT_MIDI_BASE,
  FALLBACK_FILES,
  FALLBACK_GROUPS,
  canonicalFolder,
  encodePathSegment,
  filesFor,
  groupsManifestURL,
  manifestURL,
  midiBase,
  midiFileURL,
  parseGroups,
  parseManifest,
  resolveMidiBase,
} from './midi.ts'

const n64 = 'Anders Enger Jensen - N64 Love (160 BPM D-maj).mid'
const groups = [
  ['fox trot', 'foxtrot'],
  ['jazz', 'jazz'],
  ['ragtime', 'ragtime'],
  ['blues', 'blues'],
  ['Joplin', 'joplin'],
  ['unclassified', 'unclassified'],
] as const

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
    midiFileURL('unclassified', n64, DEFAULT_MIDI_BASE),
    `${DEFAULT_MIDI_BASE}midi/unclassified/Anders%20Enger%20Jensen%20-%20N64%20Love%20%28160%20BPM%20D-maj%29.mid`,
  )
  assert.equal(
    midiFileURL('fox trot', 'Dardanella - R23-8.mid', DEFAULT_MIDI_BASE),
    `${DEFAULT_MIDI_BASE}midi/foxtrot/Dardanella%20-%20R23-8.mid`,
  )
  assert.equal(manifestURL('Joplin', DEFAULT_MIDI_BASE), `${DEFAULT_MIDI_BASE}midi/joplin/manifest.json`)
  assert.equal(manifestURL('midi/ragtime', DEFAULT_MIDI_BASE), `${DEFAULT_MIDI_BASE}midi/ragtime/manifest.json`)
})

test("every group's file URL encodes '#' and spaces, and keeps the slash", () => {
  const name = 'My Song #1.mid'
  const encoded = 'My%20Song%20%231.mid'
  for (const [label, slug] of groups) {
    const want = `${DEFAULT_MIDI_BASE}midi/${slug}/${encoded}`
    assert.equal(midiFileURL(label, name, DEFAULT_MIDI_BASE), want)
    assert.equal(midiFileURL(slug, name, DEFAULT_MIDI_BASE), want)
    assert.equal(midiFileURL(`midi/${slug}`, name, DEFAULT_MIDI_BASE), want)
    assert.equal(canonicalFolder(label), `midi/${slug}`)
    assert.equal(manifestURL(label, DEFAULT_MIDI_BASE), `${DEFAULT_MIDI_BASE}midi/${slug}/manifest.json`)
    assert.ok(FALLBACK_FILES[`midi/${slug}`]?.length)
  }
  assert.equal(
    midiFileURL('unclassified', 'Irish_medley_#10-1162-10.mid', DEFAULT_MIDI_BASE),
    `${DEFAULT_MIDI_BASE}midi/unclassified/Irish_medley_%2310-1162-10.mid`,
  )
  assert.equal(
    midiFileURL('fox trot', 'O-H-I-O (1921] - 112-2.mid', DEFAULT_MIDI_BASE),
    `${DEFAULT_MIDI_BASE}midi/foxtrot/O-H-I-O%20%281921%5D%20-%20112-2.mid`,
  )
  assert.equal(
    midiFileURL('jazz', "'Taint Nobody's Biz-ness If I Do - Fats Waller roll.mid", DEFAULT_MIDI_BASE),
    `${DEFAULT_MIDI_BASE}midi/jazz/%27Taint%20Nobody%27s%20Biz-ness%20If%20I%20Do%20-%20Fats%20Waller%20roll.mid`,
  )
  assert.equal(canonicalFolder('midi/../secret'), '')
  assert.equal(canonicalFolder('midi/foxtrot/extra'), '')
})

test('the group manifest is menu order and falls back to the six built-in groups', () => {
  assert.equal(groupsManifestURL(DEFAULT_MIDI_BASE), `${DEFAULT_MIDI_BASE}midi/manifest.json`)
  assert.equal(FALLBACK_GROUPS[0]?.slug, 'foxtrot')
  assert.equal(FALLBACK_GROUPS[0]?.label, 'fox trot')
  assert.equal(FALLBACK_GROUPS.length, 6)
  const parsed = parseGroups(
    '{"groups":[{"slug":"waltz","label":"Waltz"},{"slug":"foxtrot","label":"fox trot"}]}',
  )
  assert.deepEqual(parsed, [
    { slug: 'waltz', label: 'Waltz' },
    { slug: 'foxtrot', label: 'fox trot' },
  ])
  assert.equal(parseGroups('{"groups":[{"slug":"../x","label":"nope"}]}'), null)
  assert.equal(parseGroups('{"groups":[]}'), null)
})

test('a manifest replaces the fallback list, and a missing one does not', () => {
  assert.deepEqual(filesFor('fox trot', null), [...FALLBACK_FILES['midi/foxtrot']])
  assert.deepEqual(filesFor('midi/jazz', 'not json'), [...FALLBACK_FILES['midi/jazz']])
  assert.equal(filesFor('other', null), null)
  assert.deepEqual(filesFor('Joplin', '{"files":["Dusty.mid","New.mid"]}'), ['Dusty.mid', 'New.mid'])
  assert.deepEqual(parseManifest('["One.mid"]'), ['One.mid'])
  assert.equal(parseManifest('{"files":["../x.mid"]}'), null)
  assert.deepEqual(parseManifest('{"files":[]}'), [])
  assert.deepEqual(filesFor('foxtrot', '{"files":[]}'), [...FALLBACK_FILES['midi/foxtrot']])
})
