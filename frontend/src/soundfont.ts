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

// SampleMods is the SoundFont envelope and LFO for one zone.
// Times are seconds, depths are cents, sustain is linear gain 0–1.
// Absent on a version-1 bank; the player then uses a family default.
export type SampleMods = {
  vibDepth: number
  vibFreq: number
  vibDelay: number
  modDepth: number
  modFreq: number
  modDelay: number
  modEnvPitch: number
  modEnvAttack: number
  modEnvDecay: number
  modEnvSustain: number
  modEnvRelease: number
  attack: number
  hold: number
  decay: number
  sustain: number
  release: number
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
  mods?: SampleMods
}

// NoteSched is when a note should sound on the audio clock.
// clock() is the audio time at the moment a late sample arrives, so a
// note that has already started is not swapped from synth to sample.
export type NoteSched = {
  when?: number
  until?: number
  detune?: number
  mod?: number
  gain?: number
  channel?: number
  clock?: () => number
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

export type SampleStop = (() => void) & {
  control?: (controller: number, value: number, when: number) => void
  fade?: (seconds: number) => void
  onEnded?: (cb: () => void) => void
  cutAt?: (at: number) => void
}

export type SampleOutputDeps = {
  synth: {
    startNote(instrument: number, note: number, velocity: number, sched?: NoteSched): SampleStop
    playDrum(drum: number, velocity: number, when?: number, gain?: number): () => void
    preloadInstrument?(program: number): void
    preloadDrums?(): void
  }
  library: SampleLibrary
  startSample(bank: SampleBank, program: number, note: number, velocity: number, sched?: NoteSched): SampleStop
  playDrumSample(bank: SampleBank, drum: number, velocity: number, when?: number, gain?: number): () => void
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
  const version = bytes[4]
  const kind = bytes[5]
  const regionBytes = version >= 2 ? 46 : 14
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
    if (pos + regionBytes > bytes.length) return null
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
    const zone: SampleRegion = {
      lo,
      hi,
      root,
      tune,
      scale,
      gain: gainMilli / 1000,
      loopStart: looped ? loop0 / 10000 : null,
      loopEnd: looped ? loop1 / 10000 : null,
      audio: samples[sample],
    }
    if (version >= 2) {
      const base = pos
      pos += 32
      const sec = (n: number) => Math.max(0, n) / 1000
      const unit = (n: number) => Math.min(1, Math.max(0, n / 1000))
      zone.mods = {
        vibDepth: view.getInt16(base, true),
        vibFreq: Math.max(0, view.getInt16(base + 2, true)) / 100,
        vibDelay: sec(view.getInt16(base + 4, true)),
        modDepth: view.getInt16(base + 6, true),
        modFreq: Math.max(0, view.getInt16(base + 8, true)) / 100,
        modDelay: sec(view.getInt16(base + 10, true)),
        modEnvPitch: view.getInt16(base + 12, true),
        attack: sec(view.getInt16(base + 14, true)),
        hold: sec(view.getInt16(base + 16, true)),
        decay: sec(view.getInt16(base + 18, true)),
        sustain: unit(view.getInt16(base + 20, true)),
        release: sec(view.getInt16(base + 22, true)),
        modEnvAttack: sec(view.getInt16(base + 24, true)),
        modEnvDecay: sec(view.getInt16(base + 26, true)),
        modEnvSustain: unit(view.getInt16(base + 28, true)),
        modEnvRelease: sec(view.getInt16(base + 30, true)),
      }
    }
    regions.push(zone)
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
    startNote(instrument, note, velocity, sched) {
      const program = midi7(instrument)
      const key = midi7(note)
      const vel = midi7(velocity)
      const ready = deps.library.readyInstrument(program)
      if (ready) {
        if (regionFor(ready.regions, key)) return deps.startSample(ready, program, key, vel, sched)
        return deps.synth.startNote(program, key, vel, sched)
      }
      if (ready === null) return deps.synth.startNote(program, key, vel, sched)
      let generation = 0
      let stopCurrent: SampleStop = deps.synth.startNote(program, key, vel, sched)
      let pendingCut: number | null = null
      const endListeners: Array<() => void> = []
      const watchEnd = (voice: SampleStop) => {
        voice.onEnded?.(() => {
          if (voice === stopCurrent) for (const cb of endListeners.splice(0)) cb()
        })
      }
      watchEnd(stopCurrent)
      const mine = generation
      void loadInstrument(program).then((bank) => {
        if (generation !== mine || !bank || !regionFor(bank.regions, key)) return
        // A note that has already begun stays on the synth. Swapping
        // mid-note is the click the preload path is there to avoid.
        if (sched?.when != null && sched.clock && sched.clock() >= sched.when) return
        let next = stopCurrent
        try {
          next = deps.startSample(bank, program, key, vel, sched)
        } catch {
          return
        }
        const prev = stopCurrent
        stopCurrent = next
        watchEnd(next)
        if (pendingCut != null) next.cutAt?.(pendingCut)
        prev()
      })
      // The bank is usually still loading, so this wrapper is what the
      // player holds. Mod-wheel and steal must reach the live voice.
      const api: SampleStop = Object.assign(
        () => {
          generation += 1
          stopCurrent()
          stopCurrent = () => {}
        },
        {
          control(controller: number, value: number, when: number) {
            stopCurrent.control?.(controller, value, when)
          },
          fade(seconds: number) {
            generation += 1
            if (stopCurrent.fade) stopCurrent.fade(seconds)
            else stopCurrent()
            stopCurrent = () => {}
          },
          cutAt(at: number) {
            if (at <= (sched?.when ?? Number.NEGATIVE_INFINITY) + 0.001) {
              // Cancelled before it starts: a sample that loads later must not revive it.
              generation += 1
              stopCurrent()
              return
            }
            pendingCut = pendingCut == null ? at : Math.min(pendingCut, at)
            if (stopCurrent.cutAt) stopCurrent.cutAt(at)
            else stopCurrent()
          },
          onEnded(cb: () => void) {
            endListeners.push(cb)
          },
        },
      )
      return api
    },
    playDrum(drum, velocity, when, gain) {
      const key = midi7(drum)
      const vel = midi7(velocity)
      const ready = deps.library.readyDrums()
      if (ready) {
        if (regionFor(ready.regions, key, false)) return deps.playDrumSample(ready, key, vel, when, gain)
        return deps.synth.playDrum(key, vel, when, gain)
      }
      const stop = deps.synth.playDrum(key, vel, when, gain)
      if (ready === null) return stop
      void loadDrums()
      return stop
    },
    preloadInstrument(program: number) {
      const ready = deps.library.readyInstrument(midi7(program))
      if (ready !== undefined) return
      void loadInstrument(midi7(program))
    },
    preloadDrums() {
      if (deps.library.readyDrums() !== undefined) return
      void loadDrums()
    },
  }
}

export type DecayClass = 'piano' | 'ring' | 'sustained'

// decayClass splits General MIDI into damper pianos, undamped ringing
// instruments, and everything else. Piano key-up is a short damper.
// Harp, bells, and plucked strings ring.
export function decayClass(program: number): DecayClass {
  const p = midi7(program)
  if (p <= 7) return 'piano'
  if ((p >= 8 && p <= 15) || (p >= 24 && p <= 31) || p === 45 || p === 46 || p === 47 || p === 114) return 'ring'
  return 'sustained'
}

function ringRelease(program: number): number {
  if (program === 8 || program === 9 || program === 10 || program === 14) return 1.6
  if (program === 11 || program === 12 || program === 13) return 1.1
  if (program === 15) return 0.8
  if (program === 46) return 1.5
  if (program === 47) return 1.3
  if (program === 114) return 0.9
  if (program >= 24 && program <= 31) return 0.85
  if (program === 45) return 0.6
  return 1
}

function wantsDefaultVibrato(program: number): boolean {
  if (program < 40 || program === 45 || program === 46 || program === 47 || program === 55) return false
  if (program >= 112) return false
  if (program === 105 || program === 106 || program === 107 || program === 108) return false
  return program <= 111
}

function defaultVibrato(program: number): { depth: number; freq: number; delay: number; mod: number } {
  if (program >= 40 && program <= 51) return { depth: 20, freq: 5.2, delay: 0.22, mod: 24 }
  if (program >= 52 && program <= 54) return { depth: 16, freq: 5, delay: 0.28, mod: 18 }
  if (program >= 56 && program <= 63) return { depth: 12, freq: 4.6, delay: 0.25, mod: 20 }
  if (program >= 64 && program <= 79) return { depth: 18, freq: 5.1, delay: 0.16, mod: 22 }
  if (program >= 80 && program <= 87) return { depth: 15, freq: 5.4, delay: 0.12, mod: 28 }
  if (program >= 88 && program <= 95) return { depth: 14, freq: 4.4, delay: 0.35, mod: 16 }
  return { depth: 12, freq: 5, delay: 0.2, mod: 16 }
}

export type Performance = {
  attack: number
  hold: number
  decay: number
  sustain: number
  release: number
  playOut: boolean
  vibDepth: number
  vibFreq: number
  vibDelay: number
  modDepth: number
  modFreq: number
  modDelay: number
  modEnvPitch: number
  modEnvAttack: number
  modEnvDecay: number
  modEnvSustain: number
  modEnvRelease: number
}

const MIN_RELEASE = 0.05

// performanceFor is the envelope and vibrato actually used for a note.
// A SoundFont release shorter than 20ms is the unset default, not a real tail.
// Piano key-up stays inside about a quarter second unless the font's own
// release is already shorter than 0.3s. Unlooped ringing instruments play
// the sample out instead of stopping at the key-up.
export function performanceFor(program: number, mods: SampleMods | undefined, looped: boolean): Performance {
  const p = midi7(program)
  const kind = decayClass(p)
  const sf2Release = mods && mods.release >= 0.02 ? mods.release : null
  let release = MIN_RELEASE
  let playOut = false
  if (kind === 'piano') {
    release = sf2Release != null && sf2Release < 0.3 ? Math.max(0.03, sf2Release) : 0.18
  } else if (kind === 'ring') {
    release = sf2Release != null ? Math.max(MIN_RELEASE, sf2Release) : ringRelease(p)
    playOut = !looped
  } else {
    release = sf2Release != null ? Math.max(MIN_RELEASE, sf2Release) : Math.max(MIN_RELEASE, 0.08)
  }
  const envGiven = !!mods && (mods.attack >= 0.02 || mods.decay >= 0.02 || (mods.sustain < 0.98 && mods.release >= 0.02))
  let attack = 0.008
  let hold = 0
  let decay = 0
  let sustain = 1
  if (mods && envGiven) {
    attack = Math.max(0.003, mods.attack)
    hold = mods.hold
    decay = mods.decay
    sustain = mods.sustain
  } else if (kind === 'piano' && looped) {
    attack = 0.004
    decay = 2.2
    sustain = 0.35
  } else if (kind === 'ring' && looped) {
    attack = 0.004
    decay = 1.4
    sustain = 0.25
  } else {
    attack = 0.005
  }
  let vibDepth = 0
  let vibFreq = 5
  let vibDelay = 0.2
  let modDepth = 0
  let modFreq = 5
  let modDelay = 0.05
  if (mods && Math.abs(mods.vibDepth) > 0.5) {
    vibDepth = mods.vibDepth
    if (mods.vibFreq > 0.2) vibFreq = mods.vibFreq
    vibDelay = mods.vibDelay
  } else if (wantsDefaultVibrato(p) && kind !== 'piano') {
    const d = defaultVibrato(p)
    vibDepth = d.depth
    vibFreq = d.freq
    vibDelay = d.delay
    modDepth = d.mod
  }
  if (mods && Math.abs(mods.modDepth) > 0.5) {
    modDepth = mods.modDepth
    if (mods.modFreq > 0.2) modFreq = mods.modFreq
    modDelay = mods.modDelay
  }
  return {
    attack,
    hold,
    decay,
    sustain,
    release,
    playOut,
    vibDepth,
    vibFreq,
    vibDelay,
    modDepth,
    modFreq,
    modDelay,
    modEnvPitch: mods?.modEnvPitch ?? 0,
    modEnvAttack: mods?.modEnvAttack ?? 0,
    modEnvDecay: mods?.modEnvDecay ?? 0,
    modEnvSustain: mods?.modEnvSustain ?? 1,
    modEnvRelease: mods?.modEnvRelease ?? 0,
  }
}
