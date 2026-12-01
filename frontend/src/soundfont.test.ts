import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { test } from 'node:test'
import {
  GM_INSTRUMENTS,
  SoundfontCache,
  createSampleOutput,
  drumKitSampleURL,
  instrumentNumber,
  instrumentSampleURL,
  midi7,
  parseSoundfont,
  playbackRate,
  regionFor,
  type SampleBank,
  type SampleRegion,
} from './soundfont.ts'

function region(partial: Partial<SampleRegion> & Pick<SampleRegion, 'lo' | 'hi' | 'root'>): SampleRegion {
  return {
    tune: 0,
    scale: 100,
    gain: 1,
    loopStart: null,
    loopEnd: null,
    audio: new Uint8Array(),
    ...partial,
  }
}

function encodeBank(kind: number, samples: Uint8Array[], regions: Array<SampleRegion & { sample: number }>): Uint8Array {
  const parts: Uint8Array[] = []
  const head = new Uint8Array(8)
  head[0] = 0x47
  head[1] = 0x4e
  head[2] = 0x4d
  head[3] = 0x53
  head[4] = 1
  head[5] = kind
  const view = new DataView(head.buffer)
  view.setUint16(6, samples.length, true)
  parts.push(head)
  for (const sample of samples) {
    const len = new Uint8Array(4)
    new DataView(len.buffer).setUint32(0, sample.length, true)
    parts.push(len, sample)
  }
  const count = new Uint8Array(2)
  new DataView(count.buffer).setUint16(0, regions.length, true)
  parts.push(count)
  for (const item of regions) {
    const row = new Uint8Array(14)
    const rowView = new DataView(row.buffer)
    row[0] = item.lo
    row[1] = item.hi
    row[2] = item.root
    row[3] = item.scale
    rowView.setInt16(4, item.tune, true)
    rowView.setUint16(6, Math.round(item.gain * 1000), true)
    const loop0 = item.loopStart == null ? 0xffff : Math.round(item.loopStart * 10000)
    const loop1 = item.loopEnd == null ? 0xffff : Math.round(item.loopEnd * 10000)
    rowView.setUint16(8, loop0, true)
    rowView.setUint16(10, loop1, true)
    rowView.setUint16(12, item.sample, true)
    parts.push(row)
  }
  const size = parts.reduce((sum, part) => sum + part.length, 0)
  const out = new Uint8Array(size)
  let pos = 0
  for (const part of parts) {
    out.set(part, pos)
    pos += part.length
  }
  return out
}

test('instrument names map to per-program sample files', () => {
  assert.equal(GM_INSTRUMENTS.length, 128)
  assert.equal(instrumentSampleURL('GLOCKENSPIEL'), '/soundfont/v1/9.gms')
  assert.equal(instrumentSampleURL('  glockenspiel '), '/soundfont/v1/9.gms')
  assert.equal(instrumentSampleURL(9), '/soundfont/v1/9.gms')
  assert.equal(instrumentNumber('HONKY-TONK PIANO'), 3)
  assert.equal(instrumentSampleURL('HONKY-TONK PIANO'), '/soundfont/v1/3.gms')
  assert.equal(instrumentSampleURL('ACOUSTIC GRAND PIANO'), '/soundfont/v1/0.gms')
  assert.equal(instrumentSampleURL('GUNSHOT'), '/soundfont/v1/127.gms')
  assert.equal(instrumentSampleURL('not an instrument'), null)
  assert.equal(instrumentSampleURL(128), null)
  assert.equal(instrumentSampleURL(-1), null)
  assert.equal(drumKitSampleURL(), '/soundfont/v1/drums.gms')
  const src = readFileSync(new URL('../../pkg/nl/ext/sound/names.go', import.meta.url), 'utf8')
  const block = src.split('var instrumentNames = []string{')[1].split('}')[0]
  const names = [...block.matchAll(/"([^"]+)"/g)].map((match) => match[1])
  assert.deepEqual([...GM_INSTRUMENTS], names)
})

test('midi bytes clamp and a sparse zone pitch-shifts', () => {
  assert.equal(midi7(60.9), 60)
  assert.equal(midi7(-3), 0)
  assert.equal(midi7(200), 127)
  assert.equal(midi7(Number.NaN), 0)
  const zones = [
    region({ lo: 60, hi: 66, root: 60 }),
    region({ lo: 70, hi: 74, root: 72 }),
  ]
  assert.equal(regionFor(zones, 64)?.root, 60)
  assert.equal(regionFor(zones, 80)?.root, 72)
  assert.equal(regionFor(zones, 50)?.root, 60)
  assert.equal(regionFor([], 60), null)
  const rate = playbackRate({ root: 60, tune: 0, scale: 100 }, 64)
  assert.ok(Math.abs(rate - 2 ** (4 / 12)) < 1e-12)
  assert.ok(Math.abs(playbackRate({ root: 60, tune: 0, scale: 100 }, 72) - 2) < 1e-12)
  assert.ok(Math.abs(playbackRate({ root: 60, tune: 100, scale: 100 }, 60) - 2 ** (1 / 12)) < 1e-12)
})

test('a sample bank round-trips through the file format', () => {
  const audio = new Uint8Array([1, 2, 3, 4])
  const bytes = encodeBank(1, [audio], [
    { ...region({ lo: 72, hi: 90, root: 79, tune: -10, scale: 100, gain: 0.5, loopStart: 0.2, loopEnd: 0.8 }), sample: 0 },
  ])
  const bank = parseSoundfont(bytes)
  assert.ok(bank)
  assert.equal(bank.kind, 1)
  assert.equal(bank.regions.length, 1)
  const zone = bank.regions[0]
  assert.equal(zone.lo, 72)
  assert.equal(zone.hi, 90)
  assert.equal(zone.root, 79)
  assert.equal(zone.tune, -10)
  assert.equal(zone.gain, 0.5)
  assert.equal(zone.loopStart, 0.2)
  assert.equal(zone.loopEnd, 0.8)
  assert.deepEqual(zone.audio, audio)
  assert.equal(parseSoundfont(new Uint8Array([1, 2, 3, 4])), null)
})

test('each instrument file is fetched once and then served from memory', async () => {
  const body = encodeBank(1, [new Uint8Array([9])], [
    { ...region({ lo: 0, hi: 127, root: 60 }), sample: 0 },
  ])
  const urls: string[] = []
  const cache = new SoundfontCache(async (url) => {
    urls.push(url)
    return body
  })
  const decode = async (bytes: Uint8Array) => parseSoundfont(bytes)
  const glock = instrumentSampleURL('GLOCKENSPIEL')
  assert.ok(glock)
  const [first, second] = await Promise.all([cache.load(glock, decode), cache.load(glock, decode)])
  await cache.load(glock, decode)
  await cache.load(drumKitSampleURL(), decode)
  assert.equal(first, second)
  assert.ok(first)
  assert.equal(cache.ready(glock), first)
  assert.deepEqual(urls, [glock, drumKitSampleURL()])
})

test('a held note uses the synth until the sample loads, then switches', async () => {
  const bank: SampleBank = {
    kind: 1,
    regions: [region({ lo: 0, hi: 127, root: 60 })],
  }
  let ready: SampleBank | null | undefined
  let resolveLoad: (bank: SampleBank | null) => void = () => {}
  const gate = new Promise<SampleBank | null>((resolve) => {
    resolveLoad = resolve
  })
  let loads = 0
  const log: string[] = []
  const out = createSampleOutput({
    synth: {
      startNote(_instrument, note, velocity) {
        log.push(`synth ${note} ${velocity}`)
        return () => log.push(`synth-stop ${note}`)
      },
      playDrum(drum, velocity) {
        log.push(`synth-drum ${drum} ${velocity}`)
      },
    },
    library: {
      readyInstrument(program) {
        log.push(`ready ${program}`)
        return ready
      },
      loadInstrument() {
        loads += 1
        return gate.then((loaded) => {
          ready = loaded
          return loaded
        })
      },
      readyDrums: () => undefined,
      loadDrums: () => Promise.resolve(null),
    },
    startSample(_bank, note, velocity) {
      log.push(`sample ${note} ${velocity}`)
      return () => log.push(`sample-stop ${note}`)
    },
    playDrumSample(_bank, drum, velocity) {
      log.push(`sample-drum ${drum} ${velocity}`)
    },
  })

  const stopLow = out.startNote(9, 60, 40)
  out.startNote(9, 64, 50)
  assert.equal(loads, 1)
  assert.deepEqual(log.filter((line) => line.startsWith('synth ')), ['synth 60 40', 'synth 64 50'])
  stopLow()
  resolveLoad(bank)
  await gate
  for (let i = 0; i < 8; i++) await Promise.resolve()
  assert.deepEqual(
    log.filter((line) => line.startsWith('sample ')),
    ['sample 64 50'],
  )
  assert.ok(log.includes('synth-stop 64'))
  assert.equal(log.includes('sample 60 40'), false)

  log.length = 0
  const stop = out.startNote(200, 130, 999)
  assert.deepEqual(log, ['ready 127', 'sample 127 127'])
  stop()
  assert.deepEqual(log, ['ready 127', 'sample 127 127', 'sample-stop 127'])
})

test('a failed sample load keeps the synth, and drums wait for the kit', async () => {
  let drums: SampleBank | null | undefined
  const drumBank: SampleBank = {
    kind: 2,
    regions: [region({ lo: 38, hi: 38, root: 38 })],
  }
  let resolveDrums: (bank: SampleBank | null) => void = () => {}
  const drumGate = new Promise<SampleBank | null>((resolve) => {
    resolveDrums = resolve
  })
  const log: string[] = []
  const out = createSampleOutput({
    synth: {
      startNote(_instrument, note) {
        log.push(`synth ${note}`)
        return () => log.push(`synth-stop ${note}`)
      },
      playDrum(drum, velocity) {
        log.push(`synth-drum ${drum} ${velocity}`)
      },
    },
    library: {
      readyInstrument: () => null,
      loadInstrument: () => Promise.resolve(null),
      readyDrums: () => drums,
      loadDrums: () => drumGate.then((bank) => {
        drums = bank
        return bank
      }),
    },
    startSample(_bank, note) {
      log.push(`sample ${note}`)
      return () => {}
    },
    playDrumSample(_bank, drum, velocity) {
      log.push(`sample-drum ${drum} ${velocity}`)
    },
  })
  out.startNote(9, 60, 70)
  assert.deepEqual(log, ['synth 60'])
  out.playDrum(38, 100)
  out.playDrum(400, 10)
  assert.deepEqual(log, ['synth 60', 'synth-drum 38 100', 'synth-drum 127 10'])
  resolveDrums(drumBank)
  await drumGate
  out.playDrum(38, 90)
  out.playDrum(35, 80)
  assert.ok(log.includes('sample-drum 38 90'))
  assert.ok(log.includes('synth-drum 35 80'))
})

test('the shipped glockenspiel and drum kit cover the notes models play', () => {
  const glock = parseSoundfont(new Uint8Array(readFileSync(new URL('../public/soundfont/v1/9.gms', import.meta.url))))
  assert.ok(glock)
  assert.ok(glock.regions.length > 0)
  const high = regionFor(glock.regions, 84)
  assert.ok(high)
  assert.ok(high.audio.length > 100)
  const wide = glock.regions.find((zone) => zone.hi > zone.lo)
  assert.ok(wide)
  const other = wide.root === wide.lo ? wide.hi : wide.lo
  assert.notEqual(playbackRate(wide, other), 1)
  const drums = parseSoundfont(new Uint8Array(readFileSync(new URL('../public/soundfont/v1/drums.gms', import.meta.url))))
  assert.ok(drums)
  for (const note of [35, 38, 42, 49]) {
    assert.ok(regionFor(drums.regions, note), `drum ${note}`)
  }
  const notice = readFileSync(new URL('../public/soundfont/v1/NOTICE', import.meta.url), 'utf8')
  assert.match(notice, /MIT/)
  assert.match(notice, /Frank Wen/)
  assert.match(notice, /74594e8f4250680adf590507a306655a299935343583256f3b722c48a1bc1cb0/)
})
