// General MIDI samples for the sound extension.
//
// Fluid Release 3 (Frank Wen, MIT) is one file per program on the landing-site
// CDN. Nothing is fetched until a note or drum plays. SoundfontCache keeps the
// decoded bank in memory and fetchSoundfont stores the bytes in the Cache API.
// While a file is still loading, or if the CDN request fails, createSampleOutput
// plays the oscillator synth. A held note switches to the sample when the file arrives.

export const GM_INSTRUMENTS = [
  'ACOUSTIC GRAND PIANO',
  'BRIGHT ACOUSTIC PIANO',
  'ELECTRIC GRAND PIANO',
  'HONKY-TONK PIANO',
  'ELECTRIC PIANO 1',
  'ELECTRIC PIANO 2',
  'HARPSICHORD',
  'CLAVI',
  'CELESTA',
  'GLOCKENSPIEL',
  'MUSIC BOX',
  'VIBRAPHONE',
  'MARIMBA',
  'XYLOPHONE',
  'TUBULAR BELLS',
  'DULCIMER',
  'DRAWBAR ORGAN',
  'PERCUSSIVE ORGAN',
  'ROCK ORGAN',
  'CHURCH ORGAN',
  'REED ORGAN',
  'ACCORDION',
  'HARMONICA',
  'TANGO ACCORDION',
  'NYLON STRING GUITAR',
  'STEEL ACOUSTIC GUITAR',
  'JAZZ ELECTRIC GUITAR',
  'CLEAN ELECTRIC GUITAR',
  'MUTED ELECTRIC GUITAR',
  'OVERDRIVEN GUITAR',
  'DISTORTION GUITAR',
  'GUITAR HARMONICS',
  'ACOUSTIC BASS',
  'FINGERED ELECTRIC BASS',
  'PICKED ELECTRIC BASS',
  'FRETLESS BASS',
  'SLAP BASS 1',
  'SLAP BASS 2',
  'SYNTH BASS 1',
  'SYNTH BASS 2',
  'VIOLIN',
  'VIOLA',
  'CELLO',
  'CONTRABASS',
  'TREMOLO STRINGS',
  'PIZZICATO STRINGS',
  'ORCHESTRAL HARP',
  'TIMPANI',
  'STRING ENSEMBLE 1',
  'STRING ENSEMBLE 2',
  'SYNTH STRINGS 1',
  'SYNTH STRINGS 2',
  'CHOIR AAHS',
  'VOICE OOHS',
  'SYNTH VOICE',
  'ORCHESTRA HIT',
  'TRUMPET',
  'TROMBONE',
  'TUBA',
  'MUTED TRUMPET',
  'FRENCH HORN',
  'BRASS SECTION',
  'SYNTH BRASS 1',
  'SYNTH BRASS 2',
  'SOPRANO SAX',
  'ALTO SAX',
  'TENOR SAX',
  'BARITONE SAX',
  'OBOE',
  'ENGLISH HORN',
  'BASSOON',
  'CLARINET',
  'PICCOLO',
  'FLUTE',
  'RECORDER',
  'PAN FLUTE',
  'BLOWN BOTTLE',
  'SHAKUHACHI',
  'WHISTLE',
  'OCARINA',
  'SQUARE WAVE',
  'SAWTOOTH WAVE',
  'CALLIOPE',
  'CHIFF',
  'CHARANG',
  'VOICE',
  'FIFTHS',
  'BASS AND LEAD',
  'NEW AGE',
  'WARM',
  'POLYSYNTH',
  'CHOIR',
  'BOWED',
  'METAL',
  'HALO',
  'SWEEP',
  'RAIN',
  'SOUNDTRACK',
  'CRYSTAL',
  'ATMOSPHERE',
  'BRIGHTNESS',
  'GOBLINS',
  'ECHOES',
  'SCI-FI',
  'SITAR',
  'BANJO',
  'SHAMISEN',
  'KOTO',
  'KALIMBA',
  'BAG PIPE',
  'FIDDLE',
  'SHANAI',
  'TINKLE BELL',
  'AGOGO',
  'STEEL DRUMS',
  'WOODBLOCK',
  'TAIKO DRUM',
  'MELODIC TOM',
  'SYNTH DRUM',
  'REVERSE CYMBAL',
  'GUITAR FRET NOISE',
  'BREATH NOISE',
  'SEASHORE',
  'BIRD TWEET',
  'TELEPHONE RING',
  'HELICOPTER',
  'APPLAUSE',
  'GUNSHOT',
] as const

export const DEFAULT_SOUNDFONT_BASE = 'https://app.sapienexmachina.si/assets/soundfont/v1/'
const CACHE_NAME = 'gonetlogo-soundfont-v1'

// soundfontBase is VITE_SOUNDFONT_BASE when it is set, otherwise the landing CDN.
// A trailing slash is added so file names join cleanly.
export function soundfontBase(): string {
  const configured = import.meta.env?.VITE_SOUNDFONT_BASE
  const raw = typeof configured === 'string' ? configured.trim() : ''
  const base = raw !== '' ? raw : DEFAULT_SOUNDFONT_BASE
  return base.endsWith('/') ? base : `${base}/`
}

export type SampleRegion = {
  lo: number
  hi: number
  root: number
  tune: number
  scale: number
  gain: number
  loopStart: number | null
  loopEnd: number | null
  audio: Uint8Array
  buffer?: AudioBuffer
}

export type SampleBank = {
  kind: number
  regions: SampleRegion[]
}

export type SampleLibrary = {
  // undefined: not loaded yet. null: loaded and unusable. A bank is ready to play.
  readyInstrument(program: number): SampleBank | null | undefined
  loadInstrument(program: number): Promise<SampleBank | null>
  readyDrums(): SampleBank | null | undefined
  loadDrums(): Promise<SampleBank | null>
}

export type SampleOutputDeps = {
  synth: {
    startNote(instrument: number, note: number, velocity: number): () => void
    playDrum(drum: number, velocity: number): void
  }
  library: SampleLibrary
  startSample(bank: SampleBank, note: number, velocity: number): () => void
  playDrumSample(bank: SampleBank, drum: number, velocity: number): void
}

// midi7 truncates toward zero and clamps to a MIDI byte, matching the
// sound extension's key, velocity, and drum numbers.
export function midi7(n: number): number {
  if (!Number.isFinite(n)) return 0
  const i = Math.trunc(n)
  if (i < 0) return 0
  if (i > 127) return 127
  return i
}

function canon(name: string): string {
  return name.trim().toLowerCase().split(/\s+/).filter(Boolean).join(' ')
}

export function instrumentNumber(name: string): number | null {
  const key = canon(name)
  for (let i = 0; i < GM_INSTRUMENTS.length; i++) {
    if (canon(GM_INSTRUMENTS[i]) === key) return i
  }
  return null
}

export function instrumentSampleURL(instrument: number | string): string | null {
  const program = typeof instrument === 'number' ? instrument : instrumentNumber(instrument)
  if (program == null || program < 0 || program > 127) return null
  return `${soundfontBase()}${program}.gms`
}

export function drumKitSampleURL(): string {
  return `${soundfontBase()}drums.gms`
}

// playbackRate is the sample-rate ratio that shifts a recorded root to note.
// scale is the soundfont scaleTuning (100 is equal temperament). tune is cents.
export function playbackRate(region: Pick<SampleRegion, 'root' | 'tune' | 'scale'>, note: number): number {
  const scale = region.scale > 0 ? region.scale : 100
  const cents = (note - region.root) * scale + region.tune
  return 2 ** (cents / 1200)
}

// regionFor picks the zone that covers note. Outside the recorded range it
// picks the nearest root so a sparse zone still sounds, pitch-shifted.
// Drums pass nearest=false: a missing drum stays on the synth instead of
// playing a different piece of the kit.
export function regionFor(regions: SampleRegion[], note: number, nearest = true): SampleRegion | null {
  if (regions.length === 0) return null
  for (const region of regions) {
    if (note >= region.lo && note <= region.hi) return region
  }
  if (!nearest) return null
  let best = regions[0]
  let bestDist = Math.abs(note - best.root)
  for (let i = 1; i < regions.length; i++) {
    const dist = Math.abs(note - regions[i].root)
    if (dist < bestDist) {
      best = regions[i]
      bestDist = dist
    }
  }
  return best
}

// parseSoundfont reads a .gms bank. The bytes are GNMS, version 1.
export function parseSoundfont(bytes: Uint8Array): SampleBank | null {
  if (bytes.length < 8) return null
  if (bytes[0] !== 0x47 || bytes[1] !== 0x4e || bytes[2] !== 0x4d || bytes[3] !== 0x53) return null
  if (bytes[4] !== 1) return null
  const view = new DataView(bytes.buffer, bytes.byteOffset, bytes.byteLength)
  const kind = bytes[5]
  let pos = 6
  const sampleCount = view.getUint16(pos, true)
  pos += 2
  const samples: Uint8Array[] = []
  for (let i = 0; i < sampleCount; i++) {
    if (pos + 4 > bytes.length) return null
    const n = view.getUint32(pos, true)
    pos += 4
    if (pos + n > bytes.length) return null
    samples.push(bytes.subarray(pos, pos + n))
    pos += n
  }
  if (pos + 2 > bytes.length) return null
  const regionCount = view.getUint16(pos, true)
  pos += 2
  const regions: SampleRegion[] = []
  for (let i = 0; i < regionCount; i++) {
    if (pos + 14 > bytes.length) return null
    const lo = bytes[pos]
    const hi = bytes[pos + 1]
    const root = bytes[pos + 2]
    const scale = bytes[pos + 3]
    const tune = view.getInt16(pos + 4, true)
    const gainMilli = view.getUint16(pos + 6, true)
    const loop0 = view.getUint16(pos + 8, true)
    const loop1 = view.getUint16(pos + 10, true)
    const sample = view.getUint16(pos + 12, true)
    pos += 14
    if (sample >= samples.length) return null
    const looped = loop0 !== 0xffff && loop1 !== 0xffff && loop1 > loop0
    regions.push({
      lo,
      hi,
      root,
      tune,
      scale,
      gain: gainMilli / 1000,
      loopStart: looped ? loop0 / 10000 : null,
      loopEnd: looped ? loop1 / 10000 : null,
      audio: samples[sample],
    })
  }
  return { kind, regions }
}

export class SoundfontCache {
  private memory = new Map<string, SampleBank | null>()
  private inflight = new Map<string, Promise<SampleBank | null>>()
  private fetchBytes: (url: string) => Promise<Uint8Array | null>

  constructor(fetchBytes: (url: string) => Promise<Uint8Array | null>) {
    this.fetchBytes = fetchBytes
  }

  ready(url: string): SampleBank | null | undefined {
    if (!this.memory.has(url)) return undefined
    return this.memory.get(url) ?? null
  }

  load(url: string, decode: (bytes: Uint8Array) => Promise<SampleBank | null>): Promise<SampleBank | null> {
    if (this.memory.has(url)) return Promise.resolve(this.memory.get(url) ?? null)
    const pending = this.inflight.get(url)
    if (pending) return pending
    const task = (async () => {
      try {
        const bytes = await this.fetchBytes(url)
        if (!bytes) {
          this.memory.set(url, null)
          return null
        }
        const bank = await decode(bytes)
        this.memory.set(url, bank)
        return bank
      } catch {
        // A closed audio context or a bad frame is not cached, so the next note retries.
        return null
      }
    })()
    this.inflight.set(url, task)
    void task.finally(() => {
      if (this.inflight.get(url) === task) this.inflight.delete(url)
    })
    return task
  }
}

async function readBody(res: Response): Promise<Uint8Array | null> {
  if (!res.ok) return null
  return new Uint8Array(await res.arrayBuffer())
}

// fetchSoundfont reads one instrument file from the CDN. mode 'cors' is required
// because the page origin is not the landing site. The Cache API keeps a hit
// across reloads. A network or CORS failure returns null so the synth continues,
// and the caller does not log it.
export async function fetchSoundfont(url: string): Promise<Uint8Array | null> {
  const abs = new URL(url, location.href).href
  try {
    const cache = await caches.open(CACHE_NAME)
    const hit = await cache.match(abs)
    if (hit?.ok) return readBody(hit)
    const res = await fetch(abs, { mode: 'cors' })
    if (!res.ok) return null
    try {
      await cache.put(abs, res.clone())
    } catch {
      // A private window can refuse the Cache API. The response is still usable.
    }
    return readBody(res)
  } catch {
    try {
      const res = await fetch(abs, { mode: 'cors' })
      return await readBody(res)
    } catch {
      return null
    }
  }
}

// createSampleOutput plays a sample when the bank is ready. Until then it
// plays synth and, if the note is still held when the bank arrives, replaces
// that synth voice with the sample.
export function createSampleOutput(deps: SampleOutputDeps): SampleOutputDeps['synth'] {
  const loadingInst = new Map<number, Promise<SampleBank | null>>()
  let loadingDrums: Promise<SampleBank | null> | null = null

  const loadInstrument = (program: number) => {
    const existing = loadingInst.get(program)
    if (existing) return existing
    const task = deps.library.loadInstrument(program).finally(() => {
      if (loadingInst.get(program) === task) loadingInst.delete(program)
    })
    loadingInst.set(program, task)
    return task
  }

  const loadDrums = () => {
    if (!loadingDrums) {
      const task = deps.library.loadDrums().finally(() => {
        if (loadingDrums === task) loadingDrums = null
      })
      loadingDrums = task
    }
    return loadingDrums
  }

  return {
    startNote(instrument, note, velocity) {
      const program = midi7(instrument)
      const key = midi7(note)
      const vel = midi7(velocity)
      const ready = deps.library.readyInstrument(program)
      if (ready) {
        if (regionFor(ready.regions, key)) return deps.startSample(ready, key, vel)
        return deps.synth.startNote(program, key, vel)
      }
      if (ready === null) return deps.synth.startNote(program, key, vel)
      let generation = 0
      let stopCurrent = deps.synth.startNote(program, key, vel)
      const mine = generation
      void loadInstrument(program).then((bank) => {
        if (generation !== mine || !bank || !regionFor(bank.regions, key)) return
        let next = stopCurrent
        try {
          next = deps.startSample(bank, key, vel)
        } catch {
          return
        }
        const prev = stopCurrent
        stopCurrent = next
        prev()
      })
      return () => {
        generation += 1
        stopCurrent()
        stopCurrent = () => {}
      }
    },
    playDrum(drum, velocity) {
      const key = midi7(drum)
      const vel = midi7(velocity)
      const ready = deps.library.readyDrums()
      if (ready) {
        if (regionFor(ready.regions, key, false)) deps.playDrumSample(ready, key, vel)
        else deps.synth.playDrum(key, vel)
        return
      }
      deps.synth.playDrum(key, vel)
      if (ready === null) return
      void loadDrums()
    },
  }
}
