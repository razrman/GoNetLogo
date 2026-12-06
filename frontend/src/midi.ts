// MIDI file locations for Pianoroll and PianorollV2.
//
// The model asks the server to fetch a file (midi:load). This module is
// the browser-side base URL, built the same way as the soundfont loader:
// VITE_MIDI_BASE when it is set, otherwise the landing CDN. The server
// reads that same variable, then GONETLOGO_MIDI_BASE, so one setting
// covers a dev build and the process that parses the file.
//
// Groups live at <base>midi/<slug>/. The menu itself is
// <base>midi/manifest.json ({"groups":[{"slug","label"},...]}). The
// model reads that through midi:groups. This module keeps the same
// six as the fallback when that file is missing. Folders have no
// directory listing. manifest.json in the group names the files.
// A missing file manifest uses FALLBACK_FILES. The full lists are in
// assets/midi/<slug>/manifest.json.

export const DEFAULT_MIDI_BASE = 'https://app.sapienexmachina.si/assets/'

// Display labels are what the Pianoroll and PianorollV2 folder chooser shows. The slug
// is the directory under assets/midi/. "Joplin" matches the slug by case.
const MIDI_GROUPS: readonly { label: string; slug: string }[] = [
  { label: 'fox trot', slug: 'foxtrot' },
  { label: 'jazz', slug: 'jazz' },
  { label: 'ragtime', slug: 'ragtime' },
  { label: 'blues', slug: 'blues' },
  { label: 'Joplin', slug: 'joplin' },
  { label: 'unclassified', slug: 'unclassified' },
]

export const FALLBACK_FILES: Record<string, readonly string[]> = {
  'midi/foxtrot': ['Dardanella - R23-8.mid', 'A Little Bit Bad (1926) - R89-2.mid'],
  'midi/jazz': [
    "'Taint Nobody's Biz-ness If I Do - Fats Waller roll.mid",
    'Carolina Shout - James P. Johnson.mid',
  ],
  'midi/ragtime': ['Dusty.mid', 'SilverBell_SUP5044_eRollMIDIWexp.mid'],
  'midi/blues': ['St. Louis Blues - W. C. Handy.mid', 'Beale Street Blues - W. C. Handy.mid'],
  'midi/joplin': ['Maple Leaf Rag - Scott Joplin.mid', 'The Entertainer - Scott Joplin.mid'],
  'midi/unclassified': [
    'Anders Enger Jensen - N64 Love (160 BPM D-maj).mid',
    'Irish_medley_#10-1162-10.mid',
  ],
}

// resolveMidiBase applies an override the way soundfontBase reads
// VITE_SOUNDFONT_BASE. A trailing slash is added so file names join cleanly.
export function resolveMidiBase(configured: unknown): string {
  const raw = typeof configured === 'string' ? configured.trim() : ''
  const base = raw !== '' ? raw : DEFAULT_MIDI_BASE
  return base.endsWith('/') ? base : `${base}/`
}

export function midiBase(): string {
  return resolveMidiBase(import.meta.env?.VITE_MIDI_BASE)
}

// encodePathSegment matches Go's url.PathEscape. Spaces, '#', ']',
// apostrophes, and parentheses are percent-encoded. Unreserved
// characters are not. The caller encodes one segment at a time so a
// slash between midi and the group slug is not encoded.
export function encodePathSegment(name: string): string {
  const bytes = new TextEncoder().encode(name)
  let out = ''
  for (const b of bytes) {
    const plain =
      (b >= 0x41 && b <= 0x5a) ||
      (b >= 0x61 && b <= 0x7a) ||
      (b >= 0x30 && b <= 0x39) ||
      b === 0x2d ||
      b === 0x5f ||
      b === 0x2e ||
      b === 0x7e
    if (plain) out += String.fromCharCode(b)
    else out += '%' + b.toString(16).toUpperCase().padStart(2, '0')
  }
  return out
}

// canonicalFolder maps a chooser label, a slug, or midi/<slug> to
// midi/<slug>. Any other single safe segment is kept. "..", a
// backslash, an empty segment, or a path deeper than midi/<slug>
// returns an empty string.
export function canonicalFolder(folder: string): string {
  const trimmed = folder.trim().replace(/^\/+|\/+$/g, '')
  const key = trimmed.toLowerCase()
  for (const group of MIDI_GROUPS) {
    if (key === group.label.toLowerCase() || key === group.slug || key === `midi/${group.slug}`) {
      return `midi/${group.slug}`
    }
  }
  if (trimmed === '' || trimmed.includes('\\') || trimmed.includes('..')) return ''
  const parts = trimmed.split('/')
  if (parts.some((part) => part === '' || part === '.' || part === '..')) return ''
  if (parts.length === 1) return parts[0]
  if (parts.length === 2 && parts[0].toLowerCase() === 'midi') return `midi/${parts[1]}`
  return ''
}

function encodeFolder(folder: string): string {
  if (folder === '') return ''
  return folder.split('/').map(encodePathSegment).join('/')
}

export function midiFileURL(folder: string, name: string, base = midiBase()): string {
  const dir = encodeFolder(canonicalFolder(folder))
  const file = encodePathSegment(name.trim())
  if (dir === '') return `${base}${file}`
  return `${base}${dir}/${file}`
}

export type MidiGroup = { slug: string; label: string }

export const FALLBACK_GROUPS: readonly MidiGroup[] = MIDI_GROUPS

export function groupsManifestURL(base = midiBase()): string {
  return `${base}midi/manifest.json`
}

// parseGroups reads {"groups":[{"slug","label"},...]}. Order is the
// menu order. The first group is the default. A bad entry rejects the
// document so the caller can use FALLBACK_GROUPS.
export function parseGroups(text: string): MidiGroup[] | null {
  let data: unknown
  try {
    data = JSON.parse(text)
  } catch {
    return null
  }
  if (!data || typeof data !== 'object' || !Array.isArray((data as { groups?: unknown }).groups)) return null
  const groups: MidiGroup[] = []
  const slugs = new Set<string>()
  const labels = new Set<string>()
  for (const item of (data as { groups: unknown[] }).groups) {
    if (!item || typeof item !== 'object') return null
    const slug = (item as { slug?: unknown }).slug
    const label = (item as { label?: unknown }).label
    if (typeof slug !== 'string' || typeof label !== 'string') return null
    const cleanSlug = slug.trim()
    const cleanLabel = label.trim()
    if (!/^[A-Za-z0-9._-]{1,80}$/.test(cleanSlug) || cleanSlug === '.' || cleanSlug === '..') return null
    if (cleanLabel === '' || cleanLabel.length > 80 || /[/\\]|\.\./.test(cleanLabel)) return null
    const slugKey = cleanSlug.toLowerCase()
    const labelKey = cleanLabel.toLowerCase()
    if (slugs.has(slugKey) || labels.has(labelKey)) return null
    slugs.add(slugKey)
    labels.add(labelKey)
    groups.push({ slug: cleanSlug, label: cleanLabel })
  }
  return groups.length > 0 ? groups : null
}

export function manifestURL(folder: string, base = midiBase()): string {
  const dir = encodeFolder(canonicalFolder(folder))
  if (dir === '') return `${base}manifest.json`
  return `${base}${dir}/manifest.json`
}

// parseManifest reads {"files":[...]} or a bare JSON array. A bad name
// rejects the whole document so the caller can use the fallback list.
export function parseManifest(text: string): string[] | null {
  let data: unknown
  try {
    data = JSON.parse(text)
  } catch {
    return null
  }
  let files: unknown
  if (Array.isArray(data)) files = data
  else if (data && typeof data === 'object' && Array.isArray((data as { files?: unknown }).files)) {
    files = (data as { files: unknown[] }).files
  } else return null
  const names: string[] = []
  for (const item of files as unknown[]) {
    if (typeof item !== 'string') return null
    const name = item.trim()
    if (name === '' || name.includes('/') || name.includes('\\') || name.includes('..')) return null
    names.push(name)
  }
  return names
}

// filesFor prefers a manifest body. A missing or empty manifest uses the
// built-in list for a known group. An unknown folder with no manifest
// returns null. folder may be a chooser label, a slug, or midi/<slug>.
export function filesFor(folder: string, manifestText: string | null): string[] | null {
  if (manifestText != null && manifestText.trim() !== '') {
    const parsed = parseManifest(manifestText)
    if (parsed && parsed.length > 0) return parsed
  }
  const fallback = FALLBACK_FILES[canonicalFolder(folder)]
  return fallback ? [...fallback] : null
}
