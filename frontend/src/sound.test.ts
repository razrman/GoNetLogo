import assert from 'node:assert/strict'
import { test } from 'node:test'
import { bindSoundReset, setSharedSoundPlayer, silenceSounds, SoundPlayer, waveFor, type SoundEvent, type SoundOutput } from './sound.ts'

function harness() {
  const log: string[] = []
  const timers: Array<() => void> = []
  const out: SoundOutput = {
    startNote(instrument, note, velocity) {
      log.push(`start ${instrument} ${note} ${velocity}`)
      return () => log.push(`stop ${instrument} ${note}`)
    },
    playDrum(drum, velocity) {
      log.push(`drum ${drum} ${velocity}`)
    },
  }
  const player = new SoundPlayer(out, (ms, fn) => {
    log.push(`in ${ms}`)
    const timer = () => fn()
    timers.push(timer)
    return () => {
      const at = timers.indexOf(timer)
      if (at >= 0) timers.splice(at, 1)
    }
  })
  return { player, log, timers }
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

test('play-note starts the note and releases it when the duration elapses', () => {
  const { player, log, timers } = harness()
  player.handle([note('play-note', { duration: 0.5 })])
  assert.deepEqual(log, ['start 56 60 64', 'in 500'])
  timers[0]()
  assert.deepEqual(log, ['start 56 60 64', 'in 500', 'stop 56 60'])
})

test('stop-note ends a held note and the play-note timer does not stop it twice', () => {
  const { player, log, timers } = harness()
  player.handle([
    note('play-note', { duration: 2 }),
    note('stop-note'),
  ])
  assert.deepEqual(log, ['start 56 60 64', 'in 2000', 'stop 56 60'])
  timers[0]()
  assert.deepEqual(log, ['start 56 60 64', 'in 2000', 'stop 56 60'])
})

test('start-note holds until stop-note, and stop-music stops every note', () => {
  const { player, log } = harness()
  player.handle([
    note('start-note', { instrument: 40, note: 62, velocity: 80 }),
    note('start-note', { instrument: 56, note: 64, velocity: 40 }),
  ])
  assert.deepEqual(log, ['start 40 62 80', 'start 56 64 40'])
  player.handle([note('stop-music')])
  assert.deepEqual(log.slice(2).sort(), ['stop 40 62', 'stop 56 64'])
})

test('play-drum uses the drum and velocity, and unknown events are ignored', () => {
  const { player, log } = harness()
  player.handle([
    note('play-drum', { drum: 38, velocity: 100 }),
    note('not-a-sound'),
    note('stop-note'),
  ])
  assert.deepEqual(log, ['drum 38 100'])
})

test('play-note-later waits for the delay, and stop-instrument ends that instrument only', () => {
  const { player, log, timers } = harness()
  player.handle([
    note('start-note', { instrument: 40, note: 62, velocity: 80 }),
    note('play-note-later', { delay: 1, duration: 0.5 }),
  ])
  assert.deepEqual(log, ['start 40 62 80', 'in 1000'])
  timers[0]()
  assert.deepEqual(log, ['start 40 62 80', 'in 1000', 'start 56 60 64', 'in 500'])
  player.handle([note('stop-instrument', { instrument: 40 })])
  assert.ok(log.includes('stop 40 62'))
  assert.equal(log.includes('stop 56 60'), false)
})

test('silence stops held notes and a note that has not started', () => {
  const { player, log, timers } = harness()
  player.handle([
    note('start-note', { instrument: 40, note: 62, velocity: 80 }),
    note('play-note-later', { delay: 1, duration: 0.5 }),
  ])
  player.silence()
  assert.ok(log.includes('stop 40 62'))
  assert.equal(log.filter((line) => line.startsWith('start')).length, 1)
  for (const timer of [...timers]) timer()
  assert.equal(log.filter((line) => line.startsWith('start')).length, 1)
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

test('a glockenspiel ping is a bright triangle and a splat is a thud plus noise', () => {
  assert.equal(waveFor(9), 'triangle')
  assert.equal(waveFor(8), 'triangle')
  const { player, log } = harness()
  player.handle([
    note('play-note', { instrument: 9, note: 84, velocity: 90, duration: 0.3 }),
    note('play-drum', { drum: 35, velocity: 120 }),
    note('play-drum', { drum: 49, velocity: 80 }),
  ])
  assert.deepEqual(log, ['start 9 84 90', 'in 300', 'drum 35 120', 'drum 49 80'])
})

test('an empty event list does nothing', () => {
  const { player, log } = harness()
  player.handle(undefined)
  player.handle(null)
  player.handle([])
  assert.deepEqual(log, [])
})
