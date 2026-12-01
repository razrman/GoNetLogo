// Sound events from the sound extension. The server names the note; this
// file plays it with WebAudio. A recorded General MIDI sample is used when
// that instrument has loaded; until then the oscillator synth plays, and a
// held note switches to the sample when the file arrives. App.tsx only calls
// playFrameSounds.

import {
  createSampleOutput,
  drumKitSampleURL,
  fetchSoundfont,
  instrumentSampleURL,
  parseSoundfont,
  playbackRate,
  regionFor,
  SoundfontCache,
  type SampleBank,
  type SampleRegion,
} from './soundfont.ts'

export type SoundEvent = {
  kind: string
  instrument: number
  note: number
  velocity: number
  duration: number
  delay?: number
  drum: number
}

export interface SoundOutput {
  startNote(instrument: number, note: number, velocity: number): () => void
  playDrum(drum: number, velocity: number): void
}

export type Scheduler = (ms: number, fn: () => void) => void | (() => void)

export class SoundPlayer {
  private active = new Map<string, () => void>()
  private cancels = new Set<() => void>()
  private epoch = 0
  private out: SoundOutput
  private schedule: Scheduler

  constructor(out: SoundOutput, schedule: Scheduler) {
    this.out = out
    this.schedule = schedule
  }

  handle(events: SoundEvent[] | null | undefined): void {
    if (!events) return
    for (const ev of events) this.one(ev)
  }

  // silence stops every held note and drops notes that were waiting to start.
  silence(): void {
    this.epoch++
    for (const stop of this.active.values()) stop()
    this.active.clear()
    for (const cancel of this.cancels) cancel()
    this.cancels.clear()
  }

  private later(ms: number, fn: () => void): void {
    const epoch = this.epoch
    let cancel: void | (() => void)
    cancel = this.schedule(ms, () => {
      if (typeof cancel === 'function') this.cancels.delete(cancel)
      if (epoch !== this.epoch) return
      fn()
    })
    if (typeof cancel === 'function') this.cancels.add(cancel)
  }

  private key(instrument: number, note: number): string {
    return instrument + ':' + note
  }

  private stopKey(instrument: number, note: number): void {
    const key = this.key(instrument, note)
    const stop = this.active.get(key)
    if (!stop) return
    this.active.delete(key)
    stop()
  }

  private stopInstrument(instrument: number): void {
    const prefix = instrument + ':'
    for (const [key, stop] of this.active) {
      if (!key.startsWith(prefix)) continue
      this.active.delete(key)
      stop()
    }
  }

  private playNote(ev: SoundEvent, delaySeconds: number): void {
    const start = () => {
      this.stopKey(ev.instrument, ev.note)
      const stop = this.out.startNote(ev.instrument, ev.note, ev.velocity)
      const key = this.key(ev.instrument, ev.note)
      this.active.set(key, stop)
      const ms = Math.max(0, ev.duration) * 1000
      this.later(ms, () => {
        if (this.active.get(key) !== stop) return
        this.active.delete(key)
        stop()
      })
    }
    const wait = Math.max(0, delaySeconds) * 1000
    if (wait === 0) {
      start()
      return
    }
    this.later(wait, start)
  }

  private one(ev: SoundEvent): void {
    switch (ev.kind) {
      case 'play-note':
        this.playNote(ev, ev.delay ?? 0)
        return
      case 'play-note-later':
        this.playNote(ev, ev.delay ?? 0)
        return
      case 'start-note': {
        this.stopKey(ev.instrument, ev.note)
        const stop = this.out.startNote(ev.instrument, ev.note, ev.velocity)
        this.active.set(this.key(ev.instrument, ev.note), stop)
        return
      }
      case 'stop-note':
        this.stopKey(ev.instrument, ev.note)
        return
      case 'stop-instrument':
        this.stopInstrument(ev.instrument)
        return
      case 'stop-music':
        this.silence()
        return
      case 'play-drum':
        this.out.playDrum(ev.drum, ev.velocity)
        return
      default:
        return
    }
  }
}

let shared: SoundPlayer | null = null
let audio: AudioContext | null = null
let unloadBound = false

function browserScheduler(): Scheduler {
  return (ms, fn) => {
    const id = window.setTimeout(fn, ms)
    return () => window.clearTimeout(id)
  }
}

// silenceSounds stops sustained notes, delayed notes, and anything still
// sounding in WebAudio, then drops the context so the next model starts clean.
export function silenceSounds(): void {
  shared?.silence()
  shared = null
  const ctx = audio
  audio = null
  if (ctx && ctx.state !== 'closed') void ctx.close()
}

// setSharedSoundPlayer installs the player silenceSounds stops.
export function setSharedSoundPlayer(player: SoundPlayer | null): void {
  shared = player
}

// bindSoundReset silences playback when the page is leaving.
export function bindSoundReset(target: EventTarget): () => void {
  const fire = () => silenceSounds()
  target.addEventListener('pagehide', fire)
  target.addEventListener('beforeunload', fire)
  return () => {
    target.removeEventListener('pagehide', fire)
    target.removeEventListener('beforeunload', fire)
  }
}

function bindOnce(target: EventTarget): void {
  if (unloadBound) return
  unloadBound = true
  bindSoundReset(target)
}

export function playFrameSounds(events: SoundEvent[] | null | undefined): void {
  if (!events || events.length === 0) return
  if (typeof window === 'undefined') return
  bindOnce(window)
  if (!shared) shared = new SoundPlayer(webAudioOutput(), browserScheduler())
  shared.handle(events)
}

function audioContext(): AudioContext | null {
  const Ctx = window.AudioContext ?? (window as unknown as { webkitAudioContext?: typeof AudioContext }).webkitAudioContext
  if (!Ctx) return null
  const ctx = new Ctx()
  if (ctx.state === 'suspended') void ctx.resume()
  return ctx
}

function sharedAudio(): AudioContext | null {
  if (!audio) audio = audioContext()
  if (audio && audio.state === 'suspended') void audio.resume()
  return audio
}

export function waveFor(program: number): OscillatorType {
  const family = Math.floor(program / 8)
  // Pianos, chromatic percussion (celesta, glockenspiel, bells), basses, and strings.
  if (family === 0 || family === 1 || family === 4 || family === 5) return 'triangle'
  if (family === 2 || family === 9 || family === 11) return 'sine'
  if (family === 7 || family === 10) return 'square'
  return 'sawtooth'
}

function oscillatorOutput(): SoundOutput {
  return {
    startNote(instrument, note, velocity) {
      const ctx = sharedAudio()
      if (!ctx) return () => {}
      const osc = ctx.createOscillator()
      const gain = ctx.createGain()
      osc.type = waveFor(instrument)
      osc.frequency.value = 440 * 2 ** ((note - 69) / 12)
      const vol = Math.max(0, Math.min(1, velocity / 127)) * 0.22
      gain.gain.setValueAtTime(vol, ctx.currentTime)
      osc.connect(gain)
      gain.connect(ctx.destination)
      osc.start()
      let stopped = false
      return () => {
        if (stopped) return
        stopped = true
        const t = ctx.currentTime
        gain.gain.cancelScheduledValues(t)
        gain.gain.setValueAtTime(gain.gain.value, t)
        gain.gain.linearRampToValueAtTime(0, t + 0.03)
        osc.stop(t + 0.04)
      }
    },
    playDrum(drum, velocity) {
      const ctx = sharedAudio()
      if (!ctx) return
      const vol = Math.max(0, Math.min(1, velocity / 127)) * 0.3
      const bass = drum <= 36 || drum === 41 || drum === 43 || drum === 45 || drum === 47 || drum === 48 || drum === 50
      if (bass) {
        const osc = ctx.createOscillator()
        const gain = ctx.createGain()
        osc.type = 'sine'
        osc.frequency.setValueAtTime(drum <= 36 ? 70 : 120, ctx.currentTime)
        osc.frequency.exponentialRampToValueAtTime(40, ctx.currentTime + 0.12)
        gain.gain.setValueAtTime(vol, ctx.currentTime)
        gain.gain.exponentialRampToValueAtTime(0.001, ctx.currentTime + 0.2)
        osc.connect(gain)
        gain.connect(ctx.destination)
        osc.start()
        osc.stop(ctx.currentTime + 0.22)
        return
      }
      const frames = Math.floor(ctx.sampleRate * (drum === 42 || drum === 44 || drum === 46 ? 0.05 : 0.15))
      const buffer = ctx.createBuffer(1, frames, ctx.sampleRate)
      const data = buffer.getChannelData(0)
      for (let i = 0; i < frames; i++) data[i] = Math.random() * 2 - 1
      const src = ctx.createBufferSource()
      const gain = ctx.createGain()
      src.buffer = buffer
      gain.gain.setValueAtTime(vol, ctx.currentTime)
      gain.gain.exponentialRampToValueAtTime(0.001, ctx.currentTime + frames / ctx.sampleRate)
      src.connect(gain)
      gain.connect(ctx.destination)
      src.start()
    },
  }
}

// fonts outlives the AudioContext. silenceSounds closes the context so a new
// model starts quiet, and the decoded samples stay warm for the next note.
let fonts: SoundfontCache | null = null

function fontCache(): SoundfontCache {
  if (!fonts) fonts = new SoundfontCache(fetchSoundfont)
  return fonts
}

function copyAudio(bytes: Uint8Array): ArrayBuffer {
  const copy = new ArrayBuffer(bytes.byteLength)
  new Uint8Array(copy).set(bytes)
  return copy
}

function decodeAudio(ctx: AudioContext, data: ArrayBuffer): Promise<AudioBuffer> {
  return new Promise((resolve, reject) => {
    const pending = ctx.decodeAudioData(data, resolve, reject)
    if (pending && typeof pending.then === 'function') pending.then(resolve, reject)
  })
}

async function decodeBank(bytes: Uint8Array): Promise<SampleBank | null> {
  const parsed = parseSoundfont(bytes)
  if (!parsed) return null
  if (parsed.regions.length === 0) return parsed
  const ctx = sharedAudio()
  if (!ctx || ctx.state === 'closed') throw new Error('audio closed')
  const regions: SampleRegion[] = []
  for (const region of parsed.regions) {
    const buffer = await decodeAudio(ctx, copyAudio(region.audio))
    regions.push({ ...region, audio: new Uint8Array(), buffer })
  }
  return { kind: parsed.kind, regions }
}

function browserLibrary() {
  const cache = fontCache()
  return {
    readyInstrument(program: number) {
      const url = instrumentSampleURL(program)
      return url ? cache.ready(url) : null
    },
    loadInstrument(program: number) {
      const url = instrumentSampleURL(program)
      if (!url) return Promise.resolve(null)
      return cache.load(url, decodeBank)
    },
    readyDrums() {
      return cache.ready(drumKitSampleURL())
    },
    loadDrums() {
      return cache.load(drumKitSampleURL(), decodeBank)
    },
  }
}

function playBuffer(ctx: AudioContext, region: SampleRegion, note: number, velocity: number, drum: boolean): () => void {
  const buffer = region.buffer
  if (!buffer) return () => {}
  const src = ctx.createBufferSource()
  const gain = ctx.createGain()
  src.buffer = buffer
  const rate = drum ? 1 : Math.min(16, Math.max(0.05, playbackRate(region, note)))
  src.playbackRate.value = rate
  if (!drum && region.loopStart != null && region.loopEnd != null && region.loopEnd > region.loopStart) {
    const end = Math.min(region.loopEnd * buffer.duration, Math.max(0, buffer.duration - 0.001))
    const start = Math.min(region.loopStart * buffer.duration, end)
    if (end - start > 0.01) {
      src.loop = true
      src.loopStart = start
      src.loopEnd = end
    }
  }
  const level = (drum ? 0.3 : 0.22) * region.gain * Math.max(0, Math.min(1, velocity / 127))
  gain.gain.setValueAtTime(level, ctx.currentTime)
  src.connect(gain)
  gain.connect(ctx.destination)
  src.start()
  if (drum) return () => {}
  let stopped = false
  return () => {
    if (stopped) return
    stopped = true
    const t = ctx.currentTime
    gain.gain.cancelScheduledValues(t)
    gain.gain.setValueAtTime(gain.gain.value, t)
    gain.gain.linearRampToValueAtTime(0, t + 0.03)
    try {
      src.stop(t + 0.04)
    } catch {
      // The source already ended.
    }
  }
}

function startSampleNote(bank: SampleBank, note: number, velocity: number): () => void {
  const region = regionFor(bank.regions, note)
  const ctx = sharedAudio()
  if (!region?.buffer || !ctx) return () => {}
  return playBuffer(ctx, region, note, velocity, false)
}

function playDrumSample(bank: SampleBank, drum: number, velocity: number): void {
  const region = regionFor(bank.regions, drum)
  const ctx = sharedAudio()
  if (!region?.buffer || !ctx) return
  playBuffer(ctx, region, drum, velocity, true)
}

function webAudioOutput(): SoundOutput {
  return createSampleOutput({
    synth: oscillatorOutput(),
    library: browserLibrary(),
    startSample: startSampleNote,
    playDrumSample,
  })
}
