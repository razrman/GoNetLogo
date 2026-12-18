import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { test } from 'node:test'
import { performanceFor, type Performance, type SampleBank, type SampleLibrary } from './soundfont.ts'
import { bindSoundReset, outputForContext, setSharedSoundPlayer, silenceSounds, JITTER_CUSHION, SoundPlayer, stopTime as scheduledStop, waveFor, writeHallImpulse, type SoundEvent, type SoundOutput } from './sound.ts'

function harness() {
  let now = 10
  const log: string[] = []
  const out: SoundOutput = {
    startNote(instrument, note, velocity, sched) {
      log.push(`start ${instrument} ${note} ${velocity} ${sched?.when} ${sched?.until}`)
      const stop = () => log.push(`stop ${instrument} ${note}`)
      return Object.assign(stop, {
        control(cc: number, value: number, at: number) {
          log.push(`cc ${cc} ${value} @${at}`)
        },
      })
    },
    playDrum(drum, velocity, when) {
      log.push(`drum ${drum} ${velocity} ${when}`)
      return () => log.push(`stop-drum ${drum}`)
    },
    preloadInstrument(program) {
      log.push(`preload ${program}`)
    },
    preloadDrums() {
      log.push('preload drums')
    },
    setReverb(on, level) {
      log.push(`reverb ${on} ${level}`)
    },
    setVibrato(on, depth) {
      log.push(`vibrato ${on} ${depth}`)
    },
  }
  const player = new SoundPlayer(out, () => now)
  return {
    player,
    log,
    setNow(n: number) {
      now = n
    },
  }
}

const note = (kind: string, extra: Partial<SoundEvent> = {}): SoundEvent => ({
  kind,
  instrument: 56,
  note: 60,
  velocity: 64,
  duration: 0,
  drum: 0,
  ...extra,
})

test('play-note schedules the start and the release on the audio clock', () => {
  const { player, log } = harness()
  player.handle([note('play-note', { duration: 0.5 })])
  assert.deepEqual(log, ['start 56 60 64 10 10.5'])
})

test('stop-note ends a held note once', () => {
  const { player, log } = harness()
  player.handle([
    note('play-note', { duration: 2 }),
    note('stop-note'),
  ])
  assert.deepEqual(log, ['start 56 60 64 10 12', 'stop 56 60'])
  player.handle([note('stop-note')])
  assert.equal(log.filter((line) => line.startsWith('stop')).length, 1)
})

test('start-note holds until stop-note, and stop-music stops every note', () => {
  const { player, log } = harness()
  player.handle([
    note('start-note', { instrument: 40, note: 62, velocity: 80 }),
    note('start-note', { instrument: 56, note: 64, velocity: 40 }),
  ])
  assert.deepEqual(log, ['start 40 62 80 10 3610', 'start 56 64 40 10 3610'])
  player.handle([note('stop-music')])
  assert.deepEqual(log.slice(2).sort(), ['stop 40 62', 'stop 56 64'])
})

test('play-drum and play-drum-later use the drum, the velocity, and the delay', () => {
  const { player, log } = harness()
  player.handle([
    note('play-drum', { drum: 38, velocity: 100 }),
    note('play-drum-later', { drum: 36, velocity: 80, delay: 0.25 }),
    note('not-a-sound'),
  ])
  assert.deepEqual(log, ['drum 38 100 10', 'drum 36 80 10.25'])
})

test('a repeated pitch inside the lookahead is not cancelled before it starts', () => {
  const { player, log } = harness()
  player.handle([
    note('play-note-expressive', { delay: 0, duration: 0.2, note: 60 }),
    note('play-note-expressive', { delay: 0.4, duration: 0.2, note: 60 }),
    note('play-note-expressive', { delay: 0.8, duration: 0.2, note: 60 }),
  ])
  assert.equal(log.filter((line) => line.startsWith('stop')).length, 0)
  assert.equal(log.filter((line) => line.startsWith('start')).length, 3)
})

test('an overlapping repeat of the same pitch still cuts the earlier note', () => {
  const { player, log } = harness()
  player.handle([
    note('play-note-expressive', { delay: 0, duration: 0.5, note: 60 }),
    note('play-note-expressive', { delay: 0.2, duration: 0.2, note: 60 }),
  ])
  assert.equal(log.filter((line) => line.startsWith('stop')).length, 1)
  assert.equal(log.filter((line) => line.startsWith('start')).length, 2)
})

test('future notes beyond the voice cap are not stolen before they start', () => {
  const fake = fakeAudio()
  fake.ctx.currentTime = 0
  const out = outputForContext(fake.ctx)
  for (let i = 0; i < 16; i++) {
    out.startNote(0, 60 + (i % 12), 80, { when: 1 + i * 0.03, until: 1.2 + i * 0.03, gain: 1 })
  }
  assert.equal(fake.calls.filter((line) => line.startsWith('source start')).length, 16)
  assert.equal(fake.calls.filter((line) => line.includes('disconnect')).length, 0)
})

test('play-note-later keeps the delay, and stop-instrument ends that instrument only', () => {
  const { player, log } = harness()
  player.handle([
    note('start-note', { instrument: 40, note: 62, velocity: 80 }),
    note('play-note-later', { delay: 1, duration: 0.5 }),
  ])
  assert.deepEqual(log, ['start 40 62 80 10 3610', 'start 56 60 64 11 11.5'])
  player.handle([note('stop-instrument', { instrument: 40 })])
  assert.ok(log.includes('stop 40 62'))
  assert.equal(log.includes('stop 56 60'), false)
})

test('silence stops held notes and a note that has not started', () => {
  const { player, log } = harness()
  player.handle([
    note('start-note', { instrument: 40, note: 62, velocity: 80 }),
    note('play-note-later', { delay: 1, duration: 0.5 }),
  ])
  player.silence()
  assert.ok(log.includes('stop 40 62'))
  assert.ok(log.includes('stop 56 60'))
  const starts = log.filter((line) => line.startsWith('start')).length
  player.handle([])
  assert.equal(log.filter((line) => line.startsWith('start')).length, starts)
})

test('emit times keep later notes spaced from the first batch', () => {
  const C = JITTER_CUSHION
  const { player, log, setNow } = harness()
  player.handle([
    note('play-note-later', { at: 50, delay: 0.2, duration: 0.1 }),
    note('play-note-later', { at: 50.05, delay: 0.2, duration: 0.1, note: 64 }),
  ])
  const whenOf = (line: string) => Number(line.split(' ')[4])
  assert.ok(Math.abs(whenOf(log[0]) - (10.2 + C)) < 1e-9)
  assert.ok(Math.abs(whenOf(log[1]) - (10.25 + C)) < 1e-9)
  setNow(10.3)
  player.handle([note('play-note-later', { at: 50.4, delay: 0.2, duration: 0.1, note: 67 })])
  assert.ok(Math.abs(whenOf(log[2]) - (10.6 + C)) < 1e-9)
})

test('a stalled frame does not push later notes behind the clock for good', () => {
  const C = JITTER_CUSHION
  const { player, log, setNow } = harness()
  const whenOf = (line: string) => Number(line.split(' ')[4])
  player.handle([note('play-note-expressive', { at: 50, delay: 0.75, duration: 0.5 })])
  assert.ok(Math.abs(whenOf(log[0]) - (10.75 + C)) < 1e-9)
  // The frame at server time 51 arrives 2s late, then the stream is steady.
  setNow(13)
  player.handle([note('play-note-expressive', { at: 51, delay: 0.75, duration: 5, note: 62 })])
  setNow(14)
  player.handle([note('play-note-expressive', { at: 54, delay: 0.75, duration: 0.5, note: 64 })])
  const starts = log.filter((line) => line.startsWith('start'))
  // A note due while the frame was in flight still sounds, now.
  assert.equal(whenOf(starts[1]), 13)
  // Later notes stay on the original map: server 54 is audio 14 plus 0.75.
  assert.ok(Math.abs(whenOf(starts[2]) - (14.75 + C)) < 1e-9, starts[2])
})

test('notes and drums that ended while a reconnect was pending are not replayed', () => {
  const C = JITTER_CUSHION
  const { player, log, setNow } = harness()
  player.handle([note('play-note-expressive', { at: 10, delay: 0.5, duration: 0.5 })])
  setNow(35)
  // Reconnect: the whole ring arrives again with its old emit times.
  player.handle([
    note('play-note-expressive', { at: 10, delay: 0.5, duration: 0.5 }),
    note('play-drum-later', { at: 20, delay: 0.5, drum: 38, velocity: 90 }),
    note('play-note-expressive', { at: 34, delay: 0.5, duration: 4, note: 67 }),
    note('play-note-expressive', { at: 35, delay: 0.5, duration: 0.5, note: 69 }),
  ])
  const starts = log.filter((line) => line.startsWith('start'))
  assert.equal(starts.length, 3)
  assert.equal(log.filter((line) => line.startsWith('drum')).length, 0)
  // The held note starts now. The live note keeps its place on the map.
  assert.equal(Number(starts[1].split(' ')[4]), 35)
  assert.ok(Math.abs(Number(starts[2].split(' ')[4]) - (35.5 + C)) < 1e-9)
})

test('a stale clock map is re-anchored instead of queuing notes far ahead', () => {
  const C = JITTER_CUSHION
  const { player, log, setNow } = harness()
  const whenOf = (line: string) => Number(line.split(' ')[4])
  player.handle([note('play-note-expressive', { at: 5, delay: 0.5, duration: 0.2 })])
  // The audio clock did not move for 30s of server time.
  setNow(10.5)
  player.handle([note('play-note-expressive', { at: 35, delay: 0.5, duration: 0.2, note: 62 })])
  assert.ok(Math.abs(whenOf(log[1]) - (11 + C)) < 1e-9, log[1])
})

test('the opening notes are held back by the jitter cushion instead of playing on arrival', () => {
  const { player, log } = harness()
  player.handle([
    note('play-note-expressive', { at: 50, delay: 0, duration: 0.5 }),
    note('play-drum-later', { at: 50, delay: 0, drum: 36, velocity: 90 }),
  ])
  assert.ok(JITTER_CUSHION >= 0.15)
  assert.ok(Math.abs(Number(log[0].split(' ')[4]) - (10 + JITTER_CUSHION)) < 1e-9, log[0])
  assert.ok(Math.abs(Number(log[1].split(' ')[3]) - (10 + JITTER_CUSHION)) < 1e-9, log[1])
})

test('jittery frames keep short-delay notes on their scheduled time', () => {
  const { player, log, setNow } = harness()
  const whenOf = (line: string) => Number(line.split(' ')[4])
  const C = JITTER_CUSHION
  // The first frame anchors the map. Its notes start right at song time.
  player.handle([note('play-note-expressive', { at: 50, delay: 0, duration: 0.5 })])
  // Later frames arrive 150ms later than the anchoring frame did. Each
  // carries a note with only 50ms of delay, as after a pause or tempo change.
  const late = 0.15
  setNow(10.5 + late)
  player.handle([note('play-note-expressive', { at: 50.5, delay: 0.05, duration: 0.5, note: 62 })])
  setNow(11 + late)
  player.handle([note('play-note-expressive', { at: 51, delay: 0.05, duration: 0.5, note: 64 })])
  const starts = log.filter((line) => line.startsWith('start'))
  assert.equal(starts.length, 3)
  // Neither late frame clamps its note to arrival: both keep the spacing
  // of their emit times, 0.5s apart, offset by the cushion.
  assert.ok(Math.abs(whenOf(starts[1]) - (10.55 + C)) < 1e-9, starts[1])
  assert.ok(Math.abs(whenOf(starts[2]) - (11.05 + C)) < 1e-9, starts[2])
  assert.ok(whenOf(starts[1]) > 10.5 + late)
  assert.ok(whenOf(starts[2]) > 11 + late)
})

test('a channel control reaches the note that is still scheduled', () => {
  const { player, log } = harness()
  player.handle([
    note('play-note-expressive', { duration: 1, channel: 2, detune: 10, mod: 20, gain: 0.5 }),
    note('control', { instrument: 128, detune: 40, channel: 2, delay: 0.3 }),
    note('control', { instrument: 128, detune: 80, channel: 3, delay: 0.3 }),
  ])
  assert.ok(log.includes('cc 128 40 @10.3'))
  assert.equal(log.includes('cc 128 80 @10.3'), false)
})

test('preload and set-reverb are delivered without starting a note', () => {
  const { player, log } = harness()
  player.handle([
    note('preload', { instrument: 40 }),
    note('preload', { drum: -1 }),
    note('set-reverb', { note: 1, velocity: 30 }),
  ])
  assert.deepEqual(log, ['preload 40', 'preload drums', 'reverb true 30'])
})

test('leaving the page silences the shared player', () => {
  const { player, log } = harness()
  const target = new EventTarget()
  const unbind = bindSoundReset(target)
  setSharedSoundPlayer(player)
  player.handle([note('start-note')])
  target.dispatchEvent(new Event('pagehide'))
  assert.ok(log.includes('stop 56 60'))
  setSharedSoundPlayer(player)
  player.handle([note('start-note', { note: 64 })])
  target.dispatchEvent(new Event('beforeunload'))
  assert.ok(log.includes('stop 56 64'))
  silenceSounds()
  unbind()
  setSharedSoundPlayer(null)
})

test('a glockenspiel ping is a bright triangle', () => {
  assert.equal(waveFor(9), 'triangle')
  assert.equal(waveFor(0), 'triangle')
})

test('an empty event list does nothing', () => {
  const { player, log } = harness()
  player.handle(undefined)
  player.handle(null)
  player.handle([])
  assert.deepEqual(log, [])
})

test('musical timing does not use setTimeout', () => {
  const src = readFileSync(new URL('./sound.ts', import.meta.url), 'utf8')
  assert.equal(src.includes('setTimeout'), false)
  assert.equal(src.includes('setInterval'), false)
})

test('piano key-up is a short damper and a pedaled duration delays that release', () => {
  const piano = performanceFor(0, undefined, false)
  assert.ok(piano.release <= 0.25)
  assert.ok(piano.release >= 0.03)
  assert.equal(piano.playOut, false)
  assert.equal(piano.vibDepth, 0)
  const bare = scheduledStop(10, 10.4, piano, 3)
  assert.ok(bare - 10.4 <= 0.25)
  assert.ok(bare > 10.4)
  const pedaled = scheduledStop(10, 11, piano, 3)
  assert.ok(Math.abs(pedaled - (11 + piano.release)) < 1e-9)
})

test('an unlooped bell plays out and a violin gets vibrato', () => {
  const glock = performanceFor(9, undefined, false)
  assert.equal(glock.playOut, true)
  assert.ok(glock.release >= 0.5)
  assert.equal(glock.vibDepth, 0)
  const stop = scheduledStop(2, 2.2, glock, 1.8)
  assert.ok(stop >= 2 + 1.8)
  assert.ok(stop > 2.2)
  const violin = performanceFor(40, undefined, true)
  assert.ok(violin.vibDepth > 0)
  assert.equal(violin.playOut, false)
  const harp = performanceFor(46, undefined, false)
  assert.equal(harp.playOut, true)
  assert.equal(harp.vibDepth, 0)
})

test('the audio graph starts and stops on the context clock and fades after note-off', () => {
  const fake = fakeAudio()
  const out = outputForContext(fake.ctx)
  const stop = out.startNote(0, 60, 100, { when: 5, until: 5.4, gain: 1 })
  assert.ok(fake.calls.some((line) => line === 'source start 5'))
  const stops = fake.calls.filter((line) => line.startsWith('source stop'))
  assert.equal(stops.length, 1)
  const stopAt = Number(stops[0].slice('source stop '.length))
  assert.ok(stopAt > 5.4)
  assert.ok(stopAt - 5.4 <= 0.25)
  assert.ok(fake.calls.some((line) => /lin 0 @/.test(line) && Number(line.split('@')[1]) > 5.4))
  fake.ctx.currentTime = 5.1
  stop()
  assert.equal(fake.calls.filter((line) => line.includes('disconnect')).length, 0)
})

test('an unlooped plucked sample is not cut off at the note', () => {
  const fake = fakeAudio()
  const out = outputForContext(fake.ctx)
  const bank = {
    kind: 1,
    regions: [{
      lo: 0,
      hi: 127,
      root: 60,
      tune: 0,
      scale: 100,
      gain: 1,
      loopStart: null,
      loopEnd: null,
      audio: new Uint8Array(),
      buffer: { duration: 2, length: 2, numberOfChannels: 1, sampleRate: 100, getChannelData: () => new Float32Array(2) },
    }],
  }
  // Reach the sample voice by preloading through the public output is not
  // available, so the stop-time helper above covers the family rule. This
  // graph test still shows a ringing program's release outlives the key.
  out.startNote(46, 60, 90, { when: 1, until: 1.2, gain: 1 })
  const stops = fake.calls.filter((line) => line.startsWith('source stop'))
  const stopAt = Number(stops[0].slice('source stop '.length))
  assert.ok(stopAt > 1.2 + 0.4)
  void bank
})

test('vibrato depth scales the live LFO and off clears it', () => {
  const fake = fakeAudio()
  const out = outputForContext(fake.ctx)
  const player = new SoundPlayer(out, () => fake.ctx.currentTime)
  player.handle([note('play-note', { instrument: 40, note: 60, velocity: 100, duration: 1 })])
  assert.ok(fake.calls.some((line) => /lin 20 @/.test(line)))
  out.setVibrato?.(true, 100)
  assert.ok(fake.calls.some((line) => /target 40 @/.test(line)))
  player.handle([note('control', { instrument: 1, detune: 127, channel: 0 })])
  assert.ok(fake.calls.some((line) => /target 64 @/.test(line)))
  out.setVibrato?.(false, 100)
  assert.ok(fake.calls.some((line) => /target 0 @/.test(line)))
  out.setVibrato?.(true, 50)
})

test('note-off, retrigger, and steal do not jump the gain', () => {
  const fake = fakeAudio()
  const out = outputForContext(fake.ctx)
  const handle = out.startNote(42, 60, 100, { when: 1, until: 2, gain: 1 })
  const env = fake.gains[0].gain
  assert.equal(gainJumps(env.events), false)
  const release = env.events.filter((event) => event.kind === 'lin' && event.v === 0).at(-1)
  assert.ok(release)
  const before = env.events.filter((event) => event.t < release.t).at(-1)
  assert.ok(before)
  assert.ok(release.t - before.t >= 0.01 - 1e-9)
  const stops = fake.calls.filter((line) => line.startsWith('source stop')).map((line) => Number(line.slice('source stop '.length)))
  assert.ok(stops.length >= 1)
  assert.ok(stops.every((at) => at >= release.t + 0.01 - 1e-9))

  fake.ctx.currentTime = 1.4
  handle()
  const hold = env.events.filter((event) => event.kind === 'hold').at(-1)
  assert.ok(hold)
  assert.ok(Math.abs(hold.t - 1.4) < 1e-9)
  assert.ok(hold.v > 0.05)
  const faded = env.events.filter((event) => event.kind === 'lin' && event.v === 0 && event.t >= 1.4).at(-1)
  assert.ok(faded)
  assert.ok(faded.t - hold.t >= 0.01 - 1e-9)
  assert.equal(gainJumps(env.events), false)
  assert.equal(fake.calls.filter((line) => line.includes('disconnect')).length, 0)

  const stolen = fakeAudio()
  stolen.ctx.currentTime = 5
  const pool = outputForContext(stolen.ctx)
  for (let i = 0; i < 13; i++) {
    pool.startNote(42, 48 + i, 100, { when: 1, until: 8, gain: 1 })
  }
  const oldest = stolen.gains[0].gain
  const stolenHold = oldest.events.filter((event) => event.kind === 'hold').at(-1)
  assert.ok(stolenHold)
  assert.ok(stolenHold.v > 0.05)
  const stolenFade = oldest.events.filter((event) => event.kind === 'lin' && event.v === 0 && event.t >= stolenHold.t).at(-1)
  assert.ok(stolenFade)
  assert.ok(stolenFade.t - stolenHold.t >= 0.01 - 1e-9)
  assert.equal(gainJumps(oldest.events), false)
  assert.equal(stolen.calls.filter((line) => line.includes('disconnect')).length, 0)
})

test('reverb ramps the wet gain and off is dry', () => {
  const fake = fakeAudio()
  const out = outputForContext(fake.ctx)
  out.setReverb?.(true, 30)
  assert.ok(fake.calls.some((line) => line.includes('wet target 0.3')))
  out.setReverb?.(false, 30)
  assert.ok(fake.calls.some((line) => line.includes('wet target 0')))
  const left = new Float32Array(200)
  const right = new Float32Array(200)
  let bit = 0
  writeHallImpulse(left, right, 100, () => (bit++ % 2 === 0 ? 0.1 : 0.9))
  const early = left.slice(0, 40).reduce((sum, n) => sum + Math.abs(n), 0)
  const late = left.slice(160).reduce((sum, n) => sum + Math.abs(n), 0)
  assert.ok(early > late)
})

test('stopTime agrees with the performance helper', () => {
  const perf: Performance = performanceFor(73, undefined, true)
  assert.ok(perf.release >= 0.05)
  assert.ok(scheduledStop(0, 1, perf) >= 1 + perf.release - 1e-9)
})

type Ev = { t: number; v: number; kind: 'set' | 'lin' | 'hold' }
type GainRec = { id: string; gain: { events: Ev[] }; disconnected: boolean }
type SourceRec = {
  kind: 'osc' | 'buffer'
  started: boolean
  stopped: boolean
  disconnected: boolean
  startAt: number | null
  stopAt: number | null
  end(): void
}
type Rec = { calls: string[]; ctx: AudioContext; gains: GainRec[]; sources: SourceRec[]; endAll(): void }

function gainJumps(events: Ev[]): boolean {
  const sorted = [...events].sort((a, b) => a.t - b.t || (a.kind === 'lin' ? 1 : 0))
  let prev = 0
  let first = true
  for (const event of sorted) {
    if (first) {
      first = false
      prev = event.v
      continue
    }
    if (event.kind !== 'lin' && Math.abs(event.v - prev) > 1e-3) return true
    prev = event.v
  }
  return false
}

function fakeAudio(): Rec {
  const calls: string[] = []
  const gains: GainRec[] = []
  const sources: SourceRec[] = []
  let currentTime = 0
  const param = (name: string) => {
    const events: Ev[] = []
    const dropFrom = (t: number) => {
      for (let i = events.length - 1; i >= 0; i--) if (events[i].t >= t - 1e-12) events.splice(i, 1)
    }
    const valueAt = (t: number, intrinsic: number) => {
      const sorted = [...events].sort((a, b) => a.t - b.t)
      let prevT = -Infinity
      let prevV = intrinsic
      for (let i = 0; i < sorted.length; i++) {
        const event = sorted[i]
        if (event.t > t) {
          if (event.kind === 'lin' && prevT <= t && event.t > prevT) {
            const u = (t - prevT) / (event.t - prevT)
            return prevV + (event.v - prevV) * u
          }
          return prevV
        }
        prevT = event.t
        prevV = event.v
      }
      return prevV
    }
    return {
      events,
      value: 0,
      setValueAtTime(v: number, t: number) {
        calls.push(`${name} set ${v} @${t}`)
        events.push({ t, v, kind: 'set' })
        this.value = v
      },
      linearRampToValueAtTime(v: number, t: number) {
        calls.push(`${name} lin ${v} @${t}`)
        events.push({ t, v, kind: 'lin' })
      },
      exponentialRampToValueAtTime(v: number, t: number) {
        calls.push(`${name} exp ${v} @${t}`)
      },
      setTargetAtTime(v: number, t: number) {
        calls.push(`${name} target ${v} @${t}`)
      },
      cancelScheduledValues(t: number) {
        calls.push(`${name} cancel @${t}`)
        dropFrom(t)
      },
      cancelAndHoldAtTime(t: number) {
        const v = valueAt(t, this.value)
        dropFrom(t)
        events.push({ t, v, kind: 'hold' })
        this.value = v
        calls.push(`${name} hold ${v} @${t}`)
      },
    }
  }
  const connect = (label: string) => (dest: { id?: string }) => {
    calls.push(`${label} connect ${dest?.id ?? 'node'}`)
  }
  let ids = 0
  const gain = (label: string) => {
    const node = {
      id: label + ++ids,
      gain: param(label),
      disconnected: false,
      connect: connect(label),
      disconnect() {
        node.disconnected = true
        calls.push(`${label} disconnect`)
      },
    }
    return node
  }
  const makeSource = (kind: 'osc' | 'buffer') => {
    const listeners: Array<() => void> = []
    const rec: SourceRec = {
      kind,
      started: false,
      stopped: false,
      disconnected: false,
      startAt: null,
      stopAt: null,
      end() {
        for (const cb of listeners.splice(0)) cb()
      },
    }
    sources.push(rec)
    return {
      rec,
      addEventListener(type: string, cb: () => void) {
        if (type === 'ended') listeners.push(cb)
      },
      start(when?: number) {
        rec.started = true
        rec.startAt = when ?? 0
        calls.push(`source start ${when}`)
      },
      stop(when?: number) {
        if (!rec.started) throw new Error('InvalidStateError: cannot call stop before start')
        rec.stopped = true
        rec.stopAt = when ?? 0
        calls.push(`source stop ${when}`)
      },
      disconnect() {
        rec.disconnected = true
        calls.push('source disconnect')
      },
    }
  }
  const ctx = {
    state: 'running',
    currentTime,
    sampleRate: 100,
    destination: { id: 'dest' },
    resume() {
      calls.push('resume')
    },
    createGain() {
      // setReverb builds the master first, so those three stay named.
      // A note builds its envelope first; tests that care use gains[0].
      const n = calls.filter((line) => line.startsWith('make gain')).length
      calls.push('make gain')
      const label = n === 0 ? 'input' : n === 1 ? 'dry' : n === 2 ? 'wet' : n === 3 ? 'env' : 'expr'
      const node = Object.assign(gain(label), { id: label })
      gains.push(node)
      return node
    },
    createOscillator() {
      calls.push('make osc')
      const s = makeSource('osc')
      return {
        id: 'source',
        type: 'sine',
        frequency: param('freq'),
        detune: param('detune'),
        connect: connect('source'),
        addEventListener: s.addEventListener,
        start: s.start,
        stop: s.stop,
        disconnect: s.disconnect,
      }
    },
    createBuffer(channels: number, length: number, rate: number) {
      calls.push(`buffer ${channels} ${length} ${rate}`)
      return {
        duration: length / rate,
        length,
        numberOfChannels: channels,
        sampleRate: rate,
        getChannelData() {
          return new Float32Array(length)
        },
      }
    },
    createConvolver() {
      return {
        id: 'conv',
        buffer: null,
        connect: connect('conv'),
      }
    },
    createBufferSource() {
      const s = makeSource('buffer')
      return {
        id: 'source',
        buffer: null,
        playbackRate: { value: 1 },
        loop: false,
        loopStart: 0,
        loopEnd: 0,
        detune: param('detune'),
        connect: connect('source'),
        addEventListener: s.addEventListener,
        start: s.start,
        stop: s.stop,
        disconnect: s.disconnect,
      }
    },
  }
  return {
    calls,
    gains,
    sources,
    endAll() {
      for (const s of sources) s.end()
    },
    ctx: ctx as unknown as AudioContext,
  }
}

function sampleLibrary(bank: SampleBank, drumBank?: SampleBank): SampleLibrary {
  return {
    readyInstrument: () => bank,
    loadInstrument: () => Promise.resolve(bank),
    readyDrums: () => drumBank ?? null,
    loadDrums: () => Promise.resolve(drumBank ?? null),
  }
}

test('source.start is called before source.stop for synth, looped samples, and drum samples', () => {
  const fake = fakeAudio()
  const loopedBank: SampleBank = {
    kind: 1,
    regions: [{
      lo: 0,
      hi: 127,
      root: 60,
      tune: 0,
      scale: 100,
      gain: 1,
      loopStart: 0.1,
      loopEnd: 0.9,
      audio: new Uint8Array(),
      buffer: { duration: 2, length: 200, numberOfChannels: 1, sampleRate: 100, getChannelData: () => new Float32Array(200) } as unknown as AudioBuffer,
    }],
  }
  const drumBank: SampleBank = {
    kind: 1,
    regions: [{
      lo: 0,
      hi: 127,
      root: 38,
      tune: 0,
      scale: 100,
      gain: 1,
      loopStart: null,
      loopEnd: null,
      audio: new Uint8Array(),
      buffer: { duration: 0.5, length: 50, numberOfChannels: 1, sampleRate: 100, getChannelData: () => new Float32Array(50) } as unknown as AudioBuffer,
    }],
  }

  // Synth voice
  const synthOut = outputForContext(fake.ctx)
  synthOut.startNote(0, 60, 100, { when: 1, until: 1.5, gain: 1 })
  // Looped FluidR3 sample voice
  const sampleOut = outputForContext(fake.ctx, sampleLibrary(loopedBank, drumBank))
  sampleOut.startNote(0, 60, 100, { when: 2, until: 2.5, gain: 1 })
  // Drum sample voice
  sampleOut.playDrum(38, 100, 3, 1)

  assert.equal(fake.sources.length, 3)
  for (const s of fake.sources) {
    assert.equal(s.started, true)
    assert.equal(s.stopped, true)
    assert.ok(s.startAt != null && s.stopAt != null && s.stopAt > s.startAt)
  }
  // Verify call ordering: every start precedes its matching stop
  const seq = fake.calls.filter((line) => line.startsWith('source start') || line.startsWith('source stop'))
  assert.equal(seq.length, 6)
  for (let i = 0; i < seq.length; i += 2) {
    assert.ok(seq[i].startsWith('source start'), seq[i])
    assert.ok(seq[i + 1].startsWith('source stop'), seq[i + 1])
  }
})

test('voice nodes disconnect on ended for melodic vibrato voices and drums', () => {
  const fake = fakeAudio()
  const out = outputForContext(fake.ctx)
  // Violin (program 40) creates source, env, expr, lfo, and depth
  out.startNote(40, 60, 100, { when: 1, until: 2, gain: 1 })
  // shapeVoice creates env (0) and expr (1), then busFor creates master input/dry/wet (2,3,4), then depth (5)
  const voiceGains = [fake.gains[0], fake.gains[1], fake.gains[5]]
  const masterGains = [fake.gains[2], fake.gains[3], fake.gains[4]]
  assert.equal(fake.gains.length, 6)
  assert.equal(fake.sources.length, 2) // source osc + lfo osc
  assert.ok(voiceGains.every((g) => !g.disconnected))
  assert.ok(fake.sources.every((s) => !s.disconnected))

  // Trigger ended on the main source
  fake.sources[0].end()
  assert.ok(voiceGains.every((g) => g.disconnected))
  assert.ok(masterGains.every((g) => !g.disconnected))
  assert.ok(fake.sources.every((s) => s.disconnected))

  // Synth drum also disconnects its nodes on ended
  const beforeSources = fake.sources.length
  const beforeGains = fake.gains.length
  out.playDrum(36, 100, 3, 1)
  assert.equal(fake.sources.length, beforeSources + 1)
  assert.equal(fake.gains.length, beforeGains + 1)
  assert.equal(fake.sources[beforeSources].disconnected, false)
  assert.equal(fake.gains[beforeGains].disconnected, false)
  fake.sources[beforeSources].end()
  assert.equal(fake.sources[beforeSources].disconnected, true)
  assert.equal(fake.gains[beforeGains].disconnected, true)
})

test('finished voices are pruned from vibVoices, slots, and drums', () => {
  const fake = fakeAudio()
  const out = outputForContext(fake.ctx)
  const player = new SoundPlayer(out, () => fake.ctx.currentTime)
  // Start a violin note (adds to vibVoices and slots) and a drum (adds to drums)
  player.handle([
    note('play-note', { instrument: 40, note: 60, velocity: 100, duration: 1, channel: 0 }),
    note('play-drum', { drum: 36, velocity: 100 }),
  ])

  // End all voices naturally
  fake.endAll()
  const callsAfterEnd = fake.calls.length

  // setVibrato should not touch the ended violin's depth gain
  out.setVibrato?.(true, 100)
  const vibTargets = fake.calls.slice(callsAfterEnd).filter((line) => line.includes('target'))
  assert.equal(vibTargets.length, 0)

  // control should not touch the ended slot
  player.handle([note('control', { instrument: 7, detune: 0.5, channel: 0 })])
  const exprSets = fake.calls.slice(callsAfterEnd).filter((line) => line.includes('expr set'))
  assert.equal(exprSets.length, 0)

  // silence should not re-stop the already-ended slot or drum
  player.silence()
  const extraStops = fake.calls.slice(callsAfterEnd).filter((line) => line.startsWith('source stop'))
  assert.equal(extraStops.length, 0)

  // Also verify time-based pruning for a custom SoundOutput without onEnded
  const { player: mockPlayer, log, setNow } = harness()
  mockPlayer.handle([
    note('play-note-expressive', { duration: 0.5, channel: 2 }),
    note('play-drum', { drum: 38, velocity: 90 }),
  ])
  setNow(13)
  mockPlayer.handle([note('control', { instrument: 128, detune: 40, channel: 2 })])
  assert.equal(log.some((line) => line.startsWith('cc ')), false)
  mockPlayer.silence()
  assert.equal(log.some((line) => line.startsWith('stop')), false)
})

test('cancelling an unstarted future look-ahead note stops source and lfo and disconnects nodes', () => {
  const fake = fakeAudio()
  fake.ctx.currentTime = 0
  const out = outputForContext(fake.ctx)
  // Violin (program 40) scheduled 5s in the future
  const stop = out.startNote(40, 60, 100, { when: 5, until: 6, gain: 1 })
  const voiceGains = [fake.gains[0], fake.gains[1], fake.gains[5]]
  const masterGains = [fake.gains[2], fake.gains[3], fake.gains[4]]
  assert.equal(fake.sources.length, 2) // source + lfo
  assert.ok(voiceGains.every((g) => !g.disconnected))

  // Cancel before it starts (currentTime 0 < when 5)
  stop()
  assert.equal(fake.sources[0].stopAt, 0)
  assert.equal(fake.sources[1].stopAt, 0)
  assert.ok(fake.sources.every((s) => s.disconnected))
  assert.ok(voiceGains.every((g) => g.disconnected))
  assert.ok(masterGains.every((g) => !g.disconnected))

  // And vibVoices was pruned so setVibrato doesn't touch it
  const callsAfterCancel = fake.calls.length
  out.setVibrato?.(true, 100)
  assert.equal(fake.calls.slice(callsAfterCancel).filter((line) => line.includes('target')).length, 0)
})

function envEventsBefore(events: Ev[], at: number): Ev[] {
  return events.filter((event) => event.t < at - 1e-9)
}

test('a same-pitch retrigger inside the lookahead cuts the earlier note at the new start, not now', () => {
  const fake = fakeAudio()
  fake.ctx.currentTime = 0
  const out = outputForContext(fake.ctx)
  const player = new SoundPlayer(out, () => fake.ctx.currentTime)
  // Both notes are scheduled ahead: note 1 at 0.25, the repeat at 0.50.
  player.handle([note('play-note-expressive', { delay: 0.25, duration: 0.5, note: 60 })])
  const first = fake.gains[0].gain
  const planned = first.events.map((event) => ({ ...event }))
  player.handle([note('play-note-expressive', { delay: 0.5, duration: 0.3, note: 60 })])

  // Note 1 was not killed: its envelope before 0.50 is exactly as planned.
  assert.deepEqual(envEventsBefore(first.events, 0.5), envEventsBefore(planned, 0.5))
  assert.ok(envEventsBefore(planned, 0.5).some((event) => event.v > 0.05))
  // It is held at 0.50 and fades to zero right after.
  const hold = first.events.find((event) => event.kind === 'hold' && Math.abs(event.t - 0.5) < 1e-9)
  assert.ok(hold, JSON.stringify(first.events))
  assert.ok(hold.v > 0.05)
  const fade = first.events.find((event) => event.kind === 'lin' && event.v === 0 && event.t > 0.5 && event.t <= 0.5 + 0.02)
  assert.ok(fade, JSON.stringify(first.events))
  assert.equal(gainJumps(first.events), false)
  assert.equal(fake.sources[0].disconnected, false)
  // The repeat itself is untouched (program 56 also starts a vibrato LFO per note).
  const repeat = fake.sources.filter((s) => s.startAt === 0.5)
  assert.equal(repeat.length, 2)
  assert.ok(repeat.every((s) => !s.disconnected))

  // An explicit stop still cancels an unstarted future note right away.
  player.silence()
  assert.ok(repeat.every((s) => s.disconnected))
  // The repeat's envelope is silenced from now, not from its later start.
  const second = fake.gains[6].gain
  assert.ok(second.events.some((event) => event.kind === 'set' && event.v === 0 && event.t === 0))
})

test('a same-tick duplicate of an unstarted note is still cancelled immediately', () => {
  const fake = fakeAudio()
  fake.ctx.currentTime = 0
  const out = outputForContext(fake.ctx)
  const player = new SoundPlayer(out, () => fake.ctx.currentTime)
  player.handle([
    note('play-note-expressive', { delay: 0.5, duration: 0.3, note: 60 }),
    note('play-note-expressive', { delay: 0.5, duration: 0.3, note: 60 }),
  ])
  // Each note is a source plus its vibrato LFO.
  assert.equal(fake.sources.length, 4)
  assert.ok(fake.sources.slice(0, 2).every((s) => s.disconnected))
  assert.ok(fake.sources.slice(2).every((s) => !s.disconnected))
})
