// MIDI file locations for Pianoroll.
//
// The model asks the server to fetch a file (midi:load). This module is
// the browser-side base URL, built the same way as the soundfont loader:
// VITE_MIDI_BASE when it is set, otherwise the landing CDN. The server
// reads that same variable, then GONETLOGO_MIDI_BASE, so one setting
// covers a dev build and the process that parses the file.
//
// Folders have no directory listing. manifest.json names the files.
// Until it is uploaded, FALLBACK_FILES is what the model can still open.

export const DEFAULT_MIDI_BASE = 'https://app.sapienexmachina.si/assets/'

export const FALLBACK_FILES: Record<string, readonly string[]> = {
  pianorolls: ['Dardanella - R23-8.mid', 'Dusty.mid'],
  midifiles: [
    'Anders Enger Jensen - N64 Love (160 BPM D-maj).mid',
    'SilverBell_SUP5044_eRollMIDIWexp.mid',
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

// encodePathSegment matches Go's url.PathEscape. Spaces and parentheses
// are percent-encoded. Unreserved characters are not.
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

export function midiFileURL(folder: string, name: string, base = midiBase()): string {
  const dir = folder.trim().replace(/^\/+|\/+$/g, '')
  const file = name.trim()
  return `${base}${encodePathSegment(dir)}/${encodePathSegment(file)}`
}

export function manifestURL(folder: string, base = midiBase()): string {
  const dir = folder.trim().replace(/^\/+|\/+$/g, '')
  return `${base}${encodePathSegment(dir)}/manifest.json`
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
// built-in list for pianorolls and midifiles. An unknown folder with no
// manifest returns null.
export function filesFor(folder: string, manifestText: string | null): string[] | null {
  if (manifestText != null && manifestText.trim() !== '') {
    const parsed = parseManifest(manifestText)
    if (parsed && parsed.length > 0) return parsed
  }
  const fallback = FALLBACK_FILES[folder]
  return fallback ? [...fallback] : null
}
