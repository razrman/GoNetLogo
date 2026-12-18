// Sound events from the sound extension. The server names the note; this
// file plays it on the AudioContext clock. A recorded General MIDI sample
// is used when that instrument has loaded. Until then the oscillator plays.
// A sample that arrives after the note has started does not replace it.
// App.tsx only calls playFrameSounds.

import {
  createSampleOutput,
  drumKitSampleURL,
  fetchSoundfont,
  instrumentSampleURL,
  parseSoundfont,
  performanceFor,
  playbackRate,
  regionFor,
  SoundfontCache,
  type NoteSched,
  type Performance,
  type SampleBank,
  type SampleLibrary,
  type SampleMods,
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
  at?: number
  channel?: number
  detune?: number
  mod?: number
  gain?: number
}

export type StopFn = (() => void) & {
  control?: (controller: number, value: number, when: number) => void
  fade?: (seconds: number) => void
  onEnded?: (cb: () => void) => void
  // cutAt fades the voice out from a later time on the audio clock, so a
  // retrigger scheduled ahead lets the earlier note play until then.
  cutAt?: (at: number) => void
}

export interface SoundOutput {
  startNote(instrument: number, note: number, velocity: number, sched?: NoteSched): StopFn
  playDrum(drum: number, velocity: number, when?: number, gain?: number): StopFn
  preloadInstrument?(program: number): void
  preloadDrums?(): void
  setReverb?(on: boolean, level: number): void
  setVibrato?(on: boolean, depth: number): void
}

type Slot = {
  stop: StopFn
  when: number
  until: number
  channel: number
  instrument: number
  note: number
  tracked: boolean
}

type DrumSlot = {
  stop: StopFn
  when: number
  tracked: boolean
}

// Twelve notes of one program may sound at once. A further one steals the
// oldest that has already started. Notes that are only scheduled ahead are
// left alone, or the lookahead would silence the notes about to play.
export const VOICES_PER_PROGRAM = 12

export class SoundPlayer {
  private slots: Slot[] = []
  private drums: DrumSlot[] = []
  private out: SoundOutput
  private now: () => number
  private transport = new Transport()

  constructor(out: SoundOutput, now: () => number) {
    this.out = out
    this.now = now
  }

  handle(events: SoundEvent[] | null | undefined): void {
    if (!events) return
    for (const ev of events) this.one(ev)
  }

  // silence stops every held note and every note that is scheduled but
  // has not started. The reverb bus stays up.
  silence(): void {
    for (const slot of this.slots.slice()) slot.stop()
    this.slots = []
    for (const drum of this.drums.splice(0)) drum.stop()
  }

  private prune(now: number): void {
    this.slots = this.slots.filter((slot) => (slot.tracked ? slot.until + 10 >= now : slot.until >= now))
    this.drums = this.drums.filter((drum) => (drum.tracked ? drum.when + 10 >= now : drum.when + 2 >= now))
  }

  private keep(raw: StopFn, when: number, until: number, channel: number, instrument: number, note: number): void {
    let gone = false
    const remove = () => {
      this.slots = this.slots.filter((slot) => slot.stop !== wrapped)
    }
    const wrapped: StopFn = Object.assign(() => {
      if (gone) return
      gone = true
      remove()
      raw()
    }, {
      control: raw.control,
      fade: raw.fade,
      onEnded: raw.onEnded,
      cutAt: raw.cutAt && ((at: number) => {
        if (!gone) raw.cutAt?.(at)
      }),
    })
    const tracked = typeof raw.onEnded === 'function'
    raw.onEnded?.(remove)
    this.slots.push({ stop: wrapped, when, until, channel, instrument, note, tracked })
  }

  // cutOverlapping ends an earlier voice of this pitch only when the new
  // note would sound at the same time. A later note that is merely inside
  // the lookahead must not cancel one that has not started yet.
  // Notes are scheduled ahead, so the earlier voice is cut at the new
  // note's start, not now: it keeps its attack and body until then. Only
  // a voice that starts at or after the new note (a same-tick duplicate)
  // is cancelled outright.
  private cutOverlapping(instrument: number, note: number, when: number, until: number): void {
    const hit = this.slots.filter((slot) => slot.instrument === instrument && slot.note === note && when < slot.until && slot.when < until)
    for (const slot of hit) {
      if (slot.stop.cutAt && when > slot.when + 0.001) slot.stop.cutAt(when)
      else slot.stop()
    }
  }

  private stopPitch(instrument: number, note: number): void {
    const hit = this.slots.filter((slot) => slot.instrument === instrument && slot.note === note)
    for (const slot of hit) slot.stop()
  }

  private stopInstrument(instrument: number): void {
    const hit = this.slots.filter((slot) => slot.instrument === instrument)
    for (const slot of hit) slot.stop()
  }

  private when(ev: SoundEvent, delaySeconds: number): number {
    return this.transport.when(ev.at, delaySeconds, this.now())
  }

  // over reports a note that finished while its frame was in flight. A
  // reconnect or a stall delivers such notes late, and playing them now
  // would be a burst of sound for music that has already passed.
  private over(ev: SoundEvent, delaySeconds: number): boolean {
    if (ev.duration <= 0) return false
    const start = this.transport.intended(ev.at, delaySeconds, this.now())
    return start + ev.duration < this.now() - 0.02
  }

  private playNote(ev: SoundEvent, delaySeconds: number): void {
    this.prune(this.now())
    if (this.over(ev, delaySeconds)) return
    const when = this.when(ev, delaySeconds)
    const until = when + Math.max(0, ev.duration)
    this.cutOverlapping(ev.instrument, ev.note, when, until)
    const sched: NoteSched = {
      when,
      until,
      detune: ev.detune ?? 0,
      mod: ev.mod ?? 0,
      gain: ev.gain ?? 1,
      channel: ev.channel ?? 0,
      clock: this.now,
    }
    const stop = this.out.startNote(ev.instrument, ev.note, ev.velocity, sched)
    this.keep(stop, when, until, ev.channel ?? 0, ev.instrument, ev.note)
  }

  private playDrum(ev: SoundEvent, delaySeconds: number): void {
    const now = this.now()
    this.prune(now)
    if (this.transport.intended(ev.at, delaySeconds, now) < now - LATE_DRUM) return
    const when = this.when(ev, delaySeconds)
    const stop = this.out.playDrum(ev.drum, ev.velocity, when, ev.gain ?? 1)
    const entry: DrumSlot = { stop, when, tracked: typeof stop.onEnded === 'function' }
    stop.onEnded?.(() => {
      this.drums = this.drums.filter((drum) => drum !== entry)
    })
    this.drums.push(entry)
  }

  private one(ev: SoundEvent): void {
    switch (ev.kind) {
      case 'play-note':
      case 'play-note-later':
      case 'play-note-expressive':
        this.playNote(ev, ev.delay ?? 0)
        return
      case 'start-note': {
        this.prune(this.now())
        const when = this.when(ev, 0)
        const until = when + 3600
        this.cutOverlapping(ev.instrument, ev.note, when, until)
        const sched: NoteSched = {
          when,
          until,
          detune: ev.detune ?? 0,
          mod: ev.mod ?? 0,
          gain: ev.gain ?? 1,
          channel: ev.channel ?? 0,
          clock: this.now,
        }
        const stop = this.out.startNote(ev.instrument, ev.note, ev.velocity, sched)
        this.keep(stop, when, until, ev.channel ?? 0, ev.instrument, ev.note)
        return
      }
      case 'stop-note':
        this.stopPitch(ev.instrument, ev.note)
        return
      case 'stop-instrument':
        this.stopInstrument(ev.instrument)
        return
      case 'stop-music':
        this.silence()
        return
      case 'play-drum':
      case 'play-drum-later':
        this.playDrum(ev, ev.delay ?? 0)
        return
      case 'preload':
        if (ev.drum < 0) this.out.preloadDrums?.()
        else this.out.preloadInstrument?.(ev.instrument)
        return
      case 'control': {
        this.prune(this.now())
        const when = this.when(ev, ev.delay ?? 0)
        const cc = ev.instrument
        const value = ev.detune ?? 0
        for (const slot of this.slots) {
          if (slot.channel !== (ev.channel ?? 0)) continue
          slot.stop.control?.(cc, value, when)
        }
        return
      }
      case 'set-reverb':
        this.out.setReverb?.(ev.note !== 0, ev.velocity)
        return
      case 'set-vibrato':
        this.out.setVibrato?.(ev.note !== 0, ev.velocity)
        return
      default:
        return
    }
  }
}

// MAX_EXCESS_LEAD is how far past its own delay a note may land on the
// audio clock before the clock map is judged wrong and re-anchored.
const MAX_EXCESS_LEAD = 1.5

// LATE_DRUM is how late a drum hit may arrive and still be played. A hit
// that is later than this is a late echo, not music.
const LATE_DRUM = 0.25

// JITTER_CUSHION is a fixed playback cushion added when the clock map is
// anchored. The first event used to be placed exactly on arrival, so a
// note with little delay (the opening notes, or notes re-sent right after
// a pause or tempo change) had no slack: any frame that arrived later than
// the anchoring one landed after its due time and was clamped to now.
// Holding playback this far behind arrival gives every note that much
// extra slack, on top of the model's own scheduling lookahead.
export const JITTER_CUSHION = 0.2

class Transport {
  private offset: number | null = null

  // intended is where an event emitted at server time `at`, plus its delay,
  // belongs on the audio clock. The first event anchors the two clocks.
  // A late frame does not move the anchor: a stall or a reconnect used to
  // push every later note back by the length of the stall, and each stall
  // added to the last, so the sound ran further and further behind the
  // roll. The anchor moves only when notes would land far beyond their own
  // delay, which means the map is stale (a new clock, or a paused audio
  // clock), and then the event is placed one delay from now.
  intended(at: number | undefined, delay: number, audioNow: number): number {
    const wait = Math.max(0, delay)
    if (at == null || !Number.isFinite(at)) return audioNow + wait
    if (this.offset == null) this.offset = audioNow + JITTER_CUSHION - at
    let start = at + wait + this.offset
    if (start - audioNow - wait > MAX_EXCESS_LEAD + JITTER_CUSHION) {
      this.offset = audioNow + JITTER_CUSHION - at
      start = audioNow + JITTER_CUSHION + wait
    }
    return start
  }

  // when is intended, but never in the past.
  when(at: number | undefined, delay: number, audioNow: number): number {
    return Math.max(audioNow, this.intended(at, delay, audioNow))
  }
}

let shared: SoundPlayer | null = null
let audio: AudioContext | null = null
let master: MasterBus | null = null
let masterCtx: AudioContext | null = null
let unloadBound = false

export function silenceSounds(): void {
  shared?.silence()
  shared = null
  master = null
  masterCtx = null
  vibVoices = []
  const ctx = audio
  audio = null
  if (ctx && ctx.state !== 'closed') void ctx.close()
}

export function setSharedSoundPlayer(player: SoundPlayer | null): void {
  shared = player
}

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
  const ctx = sharedAudio()
  if (!shared) {
    const output = ctx ? webAudioOutput(ctx) : webAudioOutput(null)
    shared = new SoundPlayer(output, () => sharedAudio()?.currentTime ?? 0)
  }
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
  if (!audio || audio.state === 'closed') {
    audio = audioContext()
    master = null
  }
  if (audio && audio.state === 'suspended') void audio.resume()
  return audio
}

export function waveFor(program: number): OscillatorType {
  const family = Math.floor(program / 8)
  if (family === 0 || family === 1 || family === 4 || family === 5) return 'triangle'
  if (family === 2 || family === 9 || family === 11) return 'sine'
  if (family === 7 || family === 10) return 'square'
  return 'sawtooth'
}

export interface AudioParamLike {
  value: number
  setValueAtTime(value: number, time: number): void
  linearRampToValueAtTime(value: number, time: number): void
  exponentialRampToValueAtTime(value: number, time: number): void
  setTargetAtTime(value: number, time: number, timeConstant: number): void
  cancelScheduledValues(time: number): void
  cancelAndHoldAtTime?(time: number): void
}

export type MasterBus = {
  input: { connect(node: unknown): void }
  setReverb(on: boolean, level: number): void
}

// writeHallImpulse fills a stereo buffer with a short hall: a few early
// taps plus noise that dies out over about two seconds.
export function writeHallImpulse(left: Float32Array, right: Float32Array, rate: number, random: () => number = Math.random): void {
  const decay = 2.6
  let lowL = 0
  let lowR = 0
  for (let i = 0; i < left.length; i++) {
    const env = Math.exp(-decay * (i / rate))
    lowL += 0.18 * ((random() * 2 - 1) - lowL)
    lowR += 0.22 * ((random() * 2 - 1) - lowR)
    left[i] = lowL * env
    right[i] = lowR * env
  }
  const taps = [0.019, 0.037, 0.053]
  const amps = [0.4, 0.28, 0.18]
  for (let i = 0; i < taps.length; i++) {
    const at = Math.floor(taps[i] * rate)
    if (at >= 0 && at < left.length) {
      left[at] += amps[i]
      right[at] += amps[i] * (i % 2 === 0 ? 0.85 : -0.85)
    }
  }
}

export function createMaster(ctx: AudioContext): MasterBus {
  const input = ctx.createGain()
  const dry = ctx.createGain()
  const wet = ctx.createGain()
  const convolver = ctx.createConvolver()
  const seconds = 2
  const length = Math.max(1, Math.floor(ctx.sampleRate * seconds))
  const impulse = ctx.createBuffer(2, length, ctx.sampleRate)
  writeHallImpulse(impulse.getChannelData(0), impulse.getChannelData(1), ctx.sampleRate)
  convolver.buffer = impulse
  input.connect(dry)
  dry.connect(ctx.destination)
  input.connect(convolver)
  convolver.connect(wet)
  wet.connect(ctx.destination)
  dry.gain.setValueAtTime(1, ctx.currentTime)
  wet.gain.setValueAtTime(0, ctx.currentTime)
  return {
    input,
    setReverb(on: boolean, level: number) {
      if (ctx.state === 'suspended') void ctx.resume()
      const amount = on ? Math.max(0, Math.min(1, level / 100)) : 0
      wet.gain.setTargetAtTime(amount, ctx.currentTime, 0.05)
    },
  }
}

function busFor(ctx: AudioContext): MasterBus {
  if (!master || masterCtx !== ctx) {
    masterCtx = ctx
    master = createMaster(ctx)
  }
  return master
}

type VibVoice = {
  depth: GainNode
  vib: number
  mod: number
  wheel: number
}

// vibratoOn and vibratoScale are the sound:set-vibrato setting. Scale 1 is
// depth 50, the soundfont's own amount. Off forces every LFO to zero.
let vibratoOn = true
let vibratoScale = 1
let vibVoices: VibVoice[] = []

function vibratoAmount(v: VibVoice): number {
  if (!vibratoOn) return 0
  return v.vib * vibratoScale + v.mod * v.wheel
}

function setVibratoState(on: boolean, depth: number, now: number): void {
  vibratoOn = on
  const clamped = Math.max(0, Math.min(100, depth))
  vibratoScale = clamped / 50
  for (const voice of vibVoices) {
    try {
      voice.depth.gain.setTargetAtTime(vibratoAmount(voice), now, 0.05)
    } catch {
      // the voice has already ended
    }
  }
}

type Shaped = {
  source: AudioBufferSourceNode | OscillatorNode
  env: GainNode
  expr: GainNode
  depth: GainNode | null
  lfo: OscillatorNode | null
  vib: VibVoice | null
  when: number
}

// CLICK_FREE is the shortest gain move that does not click. Note-off, a
// same-pitch retrigger, and a stolen voice all ramp at least this long.
// The sample and its vibrato oscillator stop only after that ramp hits zero.
const CLICK_FREE = 0.01

function scheduleEnvelope(param: AudioParamLike, when: number, off: number, stop: number, peak: number, perf: Performance): void {
  const events: Array<{ t: number; v: number; ramp: boolean }> = [{ t: when, v: 0, ramp: false }]
  const attackEnd = when + Math.max(0, perf.attack)
  if (off > when) {
    if (perf.attack > 0.001 && attackEnd < off) events.push({ t: attackEnd, v: peak, ramp: true })
    else events.push({ t: Math.min(Math.max(attackEnd, when + 0.001), off), v: peak, ramp: true })
  }
  const holdEnd = attackEnd + Math.max(0, perf.hold)
  if (perf.hold > 0.001 && holdEnd < off) events.push({ t: holdEnd, v: peak, ramp: false })
  const decayStart = perf.hold > 0.001 ? holdEnd : attackEnd
  if (perf.decay > 0.001 && decayStart < off) {
    const sus = peak * perf.sustain
    const decayEnd = decayStart + perf.decay
    const destT = Math.min(decayEnd, off)
    const u = perf.decay <= 0 ? 1 : Math.max(0, Math.min(1, (destT - decayStart) / perf.decay))
    events.push({ t: destT, v: peak + (sus - peak) * u, ramp: true })
  }
  events.sort((a, b) => a.t - b.t)
  let held = 0
  let heldT = when
  for (const event of events) {
    if (event.t <= off + 1e-6) {
      held = event.v
      heldT = event.t
    }
  }
  const end = Math.max(stop, off + CLICK_FREE)
  // Hold the value the curve already has, then ramp to zero. A setValueAtTime
  // to a freshly computed level jumps and clicks at note-off.
  if (off > heldT + 0.0005) events.push({ t: off, v: held, ramp: false })
  events.push({ t: end, v: 0, ramp: true })
  events.sort((a, b) => a.t - b.t)
  param.cancelScheduledValues(when)
  let last = when - 1
  for (const event of events) {
    const t = Math.max(event.t, last + 0.0005)
    if (event.ramp) param.linearRampToValueAtTime(event.v, t)
    else param.setValueAtTime(event.v, t)
    last = t
  }
}

// rampToSilence holds the gain the ear is hearing and fades to zero.
// cancelAndHoldAtTime keeps that value. The raw .value is the last explicit
// set, which is often still 0, and setting it makes the click.
function rampToSilence(param: AudioParamLike, now: number, seconds: number): number {
  const end = now + Math.max(CLICK_FREE, seconds)
  if (param.cancelAndHoldAtTime) param.cancelAndHoldAtTime(now)
  else {
    param.cancelScheduledValues(now)
    param.setValueAtTime(param.value, now)
  }
  param.linearRampToValueAtTime(0, end)
  return end
}

// stopTime is when the release ramp reaches zero. The source stops a few
// milliseconds after that, so the waveform is not cut while the gain is
// still moving. An unlooped ringing sample runs at least to the end of
// its buffer.
export function stopTime(when: number, until: number, perf: Performance, bufferDuration?: number): number {
  const off = Math.max(when, until)
  let stop = off + Math.max(0.03, perf.release)
  if (perf.playOut && bufferDuration != null && bufferDuration > 0) {
    const natural = when + bufferDuration
    if (natural > stop) stop = natural
  }
  return stop
}

function releasePlan(when: number, until: number | undefined, perf: Performance, looped: boolean, bufferDuration: number | undefined): { releaseAt: number; gainZero: number; sourceStop: number } {
  const noteOff = until == null ? when + 3600 : Math.max(when, until)
  const gainZero = until == null ? noteOff : stopTime(when, noteOff, perf, bufferDuration)
  let releaseAt = noteOff
  let rampEnd = Math.max(gainZero, releaseAt + CLICK_FREE)
  if (!looped && bufferDuration != null && bufferDuration > 0) {
    const bufferEnd = when + bufferDuration
    if (bufferEnd < rampEnd + CLICK_FREE) {
      const release = Math.max(CLICK_FREE, perf.release)
      const faded = Math.max(when + CLICK_FREE, bufferEnd - CLICK_FREE)
      releaseAt = Math.min(noteOff, Math.max(when, faded - release))
      rampEnd = Math.max(faded, releaseAt + CLICK_FREE)
      const capped = Math.min(bufferEnd, rampEnd + CLICK_FREE)
      const sourceStop = capped > rampEnd ? capped : rampEnd + CLICK_FREE
      return { releaseAt, gainZero: rampEnd, sourceStop }
    }
  }
  return { releaseAt, gainZero: rampEnd, sourceStop: rampEnd + CLICK_FREE }
}

function shapeVoice(ctx: AudioContext, source: AudioBufferSourceNode | OscillatorNode, when: number, until: number | undefined, program: number, velocity: number, detune: number, mod: number, gain: number, looped: boolean, mods: SampleMods | undefined, bufferDuration: number | undefined): Shaped & { stopAt: number; perf: Performance } {
  const perf = performanceFor(program, mods, looped)
  const plan = releasePlan(when, until, perf, looped, bufferDuration)
  const env = ctx.createGain()
  const expr = ctx.createGain()
  const peak = (0.22 * Math.max(0, Math.min(1, velocity / 127))) * (gain > 0 ? 1 : 0)
  scheduleEnvelope(env.gain, when, plan.releaseAt, plan.gainZero, peak, perf)
  expr.gain.setValueAtTime(gain > 0 ? gain : 0, when)
  source.connect(env)
  env.connect(expr)
  const input = busFor(ctx).input as GainNode
  expr.connect(input)
  const bend = detune
  source.detune.setValueAtTime(bend, when)
  if (Math.abs(perf.modEnvPitch) > 1 && perf.modEnvAttack + perf.modEnvDecay > 0.001) {
    const attackAt = when + Math.max(0.001, perf.modEnvAttack)
    source.detune.linearRampToValueAtTime(bend + perf.modEnvPitch, attackAt)
    source.detune.linearRampToValueAtTime(bend + perf.modEnvPitch * perf.modEnvSustain, attackAt + Math.max(0.001, perf.modEnvDecay))
  }
  let lfo: OscillatorNode | null = null
  let depth: GainNode | null = null
  let vib: VibVoice | null = null
  const wheel = Math.max(0, Math.min(127, mod)) / 127
  if (Math.abs(perf.vibDepth) > 0.5 || Math.abs(perf.modDepth) > 0.5) {
    lfo = ctx.createOscillator()
    depth = ctx.createGain()
    vib = { depth, vib: perf.vibDepth, mod: perf.modDepth, wheel }
    vibVoices.push(vib)
    lfo.frequency.setValueAtTime(perf.vibFreq > 0 ? perf.vibFreq : 5, when)
    const cents = vibratoAmount(vib)
    depth.gain.setValueAtTime(0, when)
    const depthAt = when + Math.max(0, perf.vibDelay)
    if (Math.abs(cents) > 0.001 && depthAt > when + 0.001) depth.gain.linearRampToValueAtTime(cents, depthAt)
    else depth.gain.setValueAtTime(cents, when)
    lfo.connect(depth)
    depth.connect(source.detune)
    lfo.start(when)
    lfo.stop(plan.sourceStop)
  }
  source.start(when)
  if (until != null) {
    try {
      source.stop(plan.sourceStop)
    } catch {
      // already stopped
    }
  }
  return { source, env, expr, depth, lfo, vib, when, stopAt: plan.sourceStop, perf }
}

function safeDisconnect(node: { disconnect?: () => void } | null | undefined): void {
  if (!node || typeof node.disconnect !== 'function') return
  try {
    node.disconnect()
  } catch {
    // already disconnected
  }
}

function disconnectVoice(shaped: Shaped): void {
  safeDisconnect(shaped.source)
  safeDisconnect(shaped.env)
  if (shaped.expr !== shaped.env) safeDisconnect(shaped.expr)
  safeDisconnect(shaped.depth)
  safeDisconnect(shaped.lfo)
}

function voiceHandle(ctx: AudioContext, shaped: Shaped, started: boolean): StopFn {
  let done = false
  let cleaned = false
  const endListeners: Array<() => void> = []

  const cleanup = () => {
    if (cleaned) return
    cleaned = true
    done = true
    if (shaped.vib) vibVoices = vibVoices.filter((voice) => voice !== shaped.vib)
    disconnectVoice(shaped)
    for (const cb of endListeners.splice(0)) cb()
  }

  if (typeof shaped.source.addEventListener === 'function') {
    shaped.source.addEventListener('ended', cleanup, { once: true })
  }

  // A cut scheduled for a later time. An immediate stop still overrides it.
  let cutFrom: number | null = null

  const finish = (seconds: number) => {
    if (done) return
    done = true
    const t = ctx.currentTime
    const audible = t + 0.001 >= shaped.when
    let end = t
    try {
      if (audible) end = rampToSilence(shaped.env.gain, t, seconds)
      else if (cutFrom != null && cutFrom > t) {
        // Drop the fade planned for the later cut, keep what came before.
        shaped.env.gain.cancelScheduledValues(cutFrom)
        shaped.env.gain.setValueAtTime(0, t)
      } else {
        shaped.env.gain.cancelScheduledValues(t)
        shaped.env.gain.setValueAtTime(0, t)
      }
    } catch {
      // the node is already gone
    }
    if (shaped.vib) vibVoices = vibVoices.filter((voice) => voice !== shaped.vib)
    const stopAt = audible ? end + CLICK_FREE : t
    try {
      shaped.source.stop(stopAt)
    } catch {
      // stop was already scheduled after the release ramp
    }
    if (shaped.lfo) {
      try {
        shaped.lfo.stop(stopAt)
      } catch {
        // the lfo already stops after the release
      }
    }
    if (!audible) cleanup()
  }
  const stop = (() => {
    finish(CLICK_FREE)
  }) as StopFn
  stop.fade = (seconds: number) => {
    finish(Math.max(CLICK_FREE, seconds))
  }
  stop.control = (controller: number, value: number, when: number) => {
    if (done) return
    if (controller === 7) {
      shaped.expr.gain.setValueAtTime(Math.max(0, value), when)
      return
    }
    if (controller === 128) {
      shaped.source.detune.setValueAtTime(value, when)
      return
    }
    if (controller === 1 && shaped.vib) {
      shaped.vib.wheel = Math.max(0, Math.min(127, value)) / 127
      shaped.vib.depth.gain.setTargetAtTime(vibratoAmount(shaped.vib), when, 0.03)
    }
  }
  stop.cutAt = (at: number) => {
    if (done || cleaned) return
    const t = ctx.currentTime
    const cut = Math.max(t, at)
    // At or before this voice's own start there is nothing to keep.
    if (cut <= shaped.when + 0.001) {
      finish(CLICK_FREE)
      return
    }
    if (cutFrom != null && cutFrom <= cut) return
    cutFrom = cut
    try {
      const param = shaped.env.gain
      // Hold the level the envelope has at the cut, then fade. Events
      // before the cut (attack, decay, the note's own release) stay.
      if (param.cancelAndHoldAtTime) param.cancelAndHoldAtTime(cut)
      else {
        param.cancelScheduledValues(cut)
        param.setValueAtTime(param.value, cut)
      }
      param.linearRampToValueAtTime(0, cut + CLICK_FREE)
    } catch {
      // the node is already gone
    }
    // The release plan already scheduled a stop; a source can be stopped
    // only once, so this earlier stop applies only when none was set.
    const stopAt = cut + 2 * CLICK_FREE
    try {
      shaped.source.stop(stopAt)
    } catch {
      // stop was already scheduled after the release ramp
    }
    if (shaped.lfo) {
      try {
        shaped.lfo.stop(stopAt)
      } catch {
        // the lfo already stops after the release
      }
    }
  }
  stop.onEnded = (cb: () => void) => {
    if (cleaned) cb()
    else endListeners.push(cb)
  }
  void started
  return stop
}

type Pooled = { program: number; when: number; until: number; handle: StopFn }

export function outputForContext(ctx: AudioContext, library?: SampleLibrary): SoundOutput {
  return webAudioOutput(ctx, library)
}

function webAudioOutput(ctx: AudioContext | null, library?: SampleLibrary): SoundOutput {
  const pool: Pooled[] = []
  const admit = (program: number, when: number, until: number, handle: StopFn) => {
    const now = ctx ? ctx.currentTime : when
    for (let i = pool.length - 1; i >= 0; i--) {
      if (pool[i].until <= now) pool.splice(i, 1)
    }
    const sounding = pool.filter((voice) => voice.program === program && voice.when <= now)
    if (sounding.length >= VOICES_PER_PROGRAM) {
      sounding.sort((a, b) => a.when - b.when)
      const oldest = sounding[0]
      const at = pool.indexOf(oldest)
      if (at >= 0) pool.splice(at, 1)
      oldest.handle.fade?.(0.04)
    }
    pool.push({ program, when, until, handle })
    const inner = handle
    const removeFromPool = () => {
      const at = pool.findIndex((voice) => voice.handle === wrapped)
      if (at >= 0) pool.splice(at, 1)
    }
    const wrapped: StopFn = Object.assign(() => {
      removeFromPool()
      inner()
    }, { control: inner.control, fade: inner.fade, onEnded: inner.onEnded, cutAt: inner.cutAt })
    inner.onEnded?.(removeFromPool)
    pool[pool.length - 1].handle = wrapped
    return wrapped
  }

  const output: SoundOutput = {
    startNote(instrument, note, velocity, sched) {
      if (!ctx) return (() => {}) as StopFn
      if (ctx.state === 'suspended') void ctx.resume()
      const when = sched?.when ?? ctx.currentTime
      const perfLoop = false
      const osc = ctx.createOscillator()
      osc.type = waveFor(instrument)
      osc.frequency.setValueAtTime(440 * 2 ** ((note - 69) / 12), when)
      const shaped = shapeVoice(ctx, osc, when, sched?.until, instrument, velocity, sched?.detune ?? 0, sched?.mod ?? 0, sched?.gain ?? 1, perfLoop, undefined, undefined)
      return voiceHandle(ctx, shaped, true)
    },
    playDrum(drum, velocity, when, gain) {
      if (!ctx) return (() => {}) as StopFn
      if (ctx.state === 'suspended') void ctx.resume()
      const start = when ?? ctx.currentTime
      const vol = Math.max(0, Math.min(1, velocity / 127)) * 0.3 * (gain ?? 1)
      const bass = drum <= 36 || drum === 41 || drum === 43 || drum === 45 || drum === 47 || drum === 48 || drum === 50
      if (bass) {
        const osc = ctx.createOscillator()
        const env = ctx.createGain()
        osc.type = 'sine'
        osc.frequency.setValueAtTime(drum <= 36 ? 70 : 120, start)
        osc.frequency.exponentialRampToValueAtTime(40, start + 0.12)
        env.gain.setValueAtTime(vol, start)
        env.gain.exponentialRampToValueAtTime(0.001, start + 0.2)
        osc.connect(env)
        env.connect(busFor(ctx).input as GainNode)
        osc.start(start)
        osc.stop(start + 0.22)
        return voiceHandle(ctx, { source: osc, env, expr: env, depth: null, lfo: null, vib: null, when: start }, true)
      }
      const frames = Math.floor(ctx.sampleRate * (drum === 42 || drum === 44 || drum === 46 ? 0.05 : 0.15))
      const buffer = ctx.createBuffer(1, frames, ctx.sampleRate)
      const data = buffer.getChannelData(0)
      for (let i = 0; i < frames; i++) data[i] = Math.random() * 2 - 1
      const src = ctx.createBufferSource()
      const env = ctx.createGain()
      src.buffer = buffer
      env.gain.setValueAtTime(vol, start)
      env.gain.exponentialRampToValueAtTime(0.001, start + frames / ctx.sampleRate)
      src.connect(env)
      env.connect(busFor(ctx).input as GainNode)
      src.start(start)
      src.stop(start + frames / ctx.sampleRate)
      return voiceHandle(ctx, { source: src, env, expr: env, depth: null, lfo: null, vib: null, when: start }, true)
    },
    setReverb(on, level) {
      if (!ctx) return
      busFor(ctx).setReverb(on, level)
    },
    setVibrato(on, depth) {
      if (!ctx) return
      setVibratoState(on, depth, ctx.currentTime)
    },
  }

  if (!ctx) return output

  const sampleOut = createSampleOutput({
    synth: output,
    library: library ?? browserLibrary(),
    startSample(bank, program, note, velocity, sched) {
      return startSampleNote(ctx, bank, program, note, velocity, sched)
    },
    playDrumSample(bank, drum, velocity, when, gain) {
      return playDrumSample(ctx, bank, drum, velocity, when, gain)
    },
  })

  return {
    startNote(instrument, note, velocity, sched) {
      const handle = sampleOut.startNote(instrument, note, velocity, sched)
      return admit(instrument, sched?.when ?? ctx.currentTime, sched?.until ?? Number.POSITIVE_INFINITY, handle as StopFn)
    },
    playDrum(drum, velocity, when, gain) {
      return sampleOut.playDrum(drum, velocity, when, gain) ?? (() => {})
    },
    preloadInstrument(program) {
      sampleOut.preloadInstrument?.(program)
    },
    preloadDrums() {
      sampleOut.preloadDrums?.()
    },
    setReverb(on, level) {
      output.setReverb?.(on, level)
    },
    setVibrato(on, depth) {
      output.setVibrato?.(on, depth)
    },
  }
}

function startSampleNote(ctx: AudioContext, bank: SampleBank, program: number, note: number, velocity: number, sched?: NoteSched): StopFn {
  const region = regionFor(bank.regions, note)
  if (!region?.buffer) return (() => {}) as StopFn
  return playSample(ctx, region, program, note, velocity, false, sched)
}

function playDrumSample(ctx: AudioContext, bank: SampleBank, drum: number, velocity: number, when?: number, gain?: number): StopFn {
  const region = regionFor(bank.regions, drum, false)
  if (!region?.buffer) return (() => {}) as StopFn
  return playSample(ctx, region, 128, drum, velocity, true, { when, gain, until: when != null && region.buffer ? when + region.buffer.duration : undefined })
}

function playSample(ctx: AudioContext, region: SampleRegion, program: number, note: number, velocity: number, drum: boolean, sched?: NoteSched): StopFn {
  const buffer = region.buffer
  if (!buffer) return (() => {}) as StopFn
  if (ctx.state === 'suspended') void ctx.resume()
  const when = sched?.when ?? ctx.currentTime
  const src = ctx.createBufferSource()
  src.buffer = buffer
  const looped = !drum && region.loopStart != null && region.loopEnd != null && region.loopEnd > region.loopStart
  if (!drum) {
    src.playbackRate.value = Math.min(16, Math.max(0.05, playbackRate(region, note)))
  }
  if (looped && region.loopStart != null && region.loopEnd != null) {
    const end = Math.min(region.loopEnd * buffer.duration, Math.max(0, buffer.duration - 0.001))
    const start = Math.min(region.loopStart * buffer.duration, end)
    if (end - start > 0.01) {
      src.loop = true
      src.loopStart = start
      src.loopEnd = end
    }
  }
  const shaped = shapeVoice(
    ctx,
    src,
    when,
    drum ? when + buffer.duration : sched?.until,
    program,
    velocity,
    sched?.detune ?? 0,
    sched?.mod ?? 0,
    (sched?.gain ?? 1) * region.gain,
    src.loop,
    region.mods,
    buffer.duration,
  )
  // shapeVoice already started src and scheduled its stop from the release plan.
  return voiceHandle(ctx, shaped, true)
}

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
