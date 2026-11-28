// End-to-end: edit Widgets YAML, Apply, then Arrange.
// Serves the production UI from the Go server. Run:
//   node frontend/e2e/arrange-apply.mjs
// GONETLOGO_URL defaults to http://127.0.0.1:8080

import { chromium } from 'playwright-core'

const url = process.env.GONETLOGO_URL || 'http://127.0.0.1:8080'
const chrome = process.env.CHROME_PATH || '/usr/local/bin/google-chrome'

function opName(body) {
  if (!body) return ''
  try {
    const json = JSON.parse(body)
    const q = json.query || ''
    const m = q.match(/\b(query|mutation|subscription)\s+(\w+)/)
    return m ? m[2] : q.slice(0, 40)
  } catch {
    return ''
  }
}

function editSlider(yaml) {
  const parts = yaml.split(/(?=^- )/m)
  let changed = false
  const next = parts.map((part) => {
    if (!part.includes('kind: slider') || !part.includes('variable: density')) return part
    changed = true
    return part
      .replace('display: density\n', 'display: tree density\n')
      .replace('min: 0\n', 'min: 5\n')
      .replace('max: 100\n', 'max: 80\n')
      .replace(/^([ \t]*x:)[ \t]*\d+\s*$/m, '$1 48')
  }).map((part) => {
    if (!part.includes('kind: view')) return part
    return part
      .replace(/^([ \t]*width:)[ \t]*\d+\s*$/m, '$1 500')
      .replace(/^([ \t]*height:)[ \t]*\d+\s*$/m, '$1 420')
  })
  if (!changed) throw new Error('slider density was not in the draft')
  return next.join('')
}

function hasEdits(text) {
  return text.includes('tree density') && text.includes('min: 5') && text.includes('max: 80') && text.includes('width: 500') && text.includes('height: 420')
}

const browser = await chromium.launch({
  executablePath: chrome,
  headless: true,
  args: ['--no-sandbox', '--disable-dev-shm-usage'],
})
const page = await browser.newPage()
const traffic = []
page.on('request', (req) => {
  if (!req.url().includes('/graphql')) return
  const body = req.postData() || ''
  traffic.push({ kind: 'req', method: req.method(), op: opName(body), body })
})
page.on('response', async (res) => {
  if (!res.url().includes('/graphql')) return
  const req = res.request()
  const op = opName(req.postData() || '')
  let text = ''
  try {
    text = await res.text()
  } catch {
    text = ''
  }
  let data = null
  try {
    data = JSON.parse(text)
  } catch {
    data = null
  }
  traffic.push({
    kind: 'res',
    status: res.status(),
    op,
    hasEdits: hasEdits(text),
    hasDensity: text.includes('display: density'),
    data,
    snippet: text.slice(0, 180),
  })
})

await page.goto(url, { waitUntil: 'domcontentloaded' })
const stop = page.getByRole('banner').getByRole('button', { name: 'stop', exact: true })
await stop.waitFor({ timeout: 20000 })
await stop.click()
await page.getByRole('banner').getByRole('button', { name: 'go', exact: true }).waitFor()

await page.getByRole('button', { name: 'Widgets' }).click()
const yaml = page.getByRole('textbox', { name: 'Widget YAML' })
await yaml.waitFor()
await page.waitForFunction(() => {
  const el = document.querySelector('textarea[aria-label="Widget YAML"]')
  return el && el.value.includes('variable: density')
}, null, { timeout: 15000 })

const before = await yaml.inputValue()
const edited = editSlider(before)
await yaml.fill(edited)
await page.getByRole('button', { name: 'Apply', exact: true }).click()
await page.waitForTimeout(800)
const afterApply = await yaml.inputValue()

const sessionId = traffic.map((row) => row.data?.data?.createSession?.id || '').find(Boolean)

let direct = ''
if (sessionId) {
  const res = await page.evaluate(async (id) => {
    const r = await fetch('/graphql', {
      method: 'POST',
      headers: { 'content-type': 'application/json' },
      cache: 'no-store',
      body: JSON.stringify({
        query: 'query WidgetYAML($id: ID!) { widgetYaml(sessionId: $id) }',
        variables: { id },
      }),
    })
    return r.text()
  }, sessionId)
  direct = res
}

await page.getByRole('button', { name: 'Interface' }).click()
await page.getByRole('button', { name: 'Arrange', exact: true }).click()
await page.getByRole('dialog').getByRole('button', { name: 'Arrange', exact: true }).click()
await page.waitForTimeout(1000)
const interfaceState = await page.evaluate(() => {
  const sliders = [...document.querySelectorAll('.widget.slider')].map((el) => ({
    label: el.querySelector('.label')?.textContent ?? '',
    min: el.querySelector('input')?.getAttribute('min') ?? '',
    max: el.querySelector('input')?.getAttribute('max') ?? '',
  }))
  return sliders
})

await page.getByRole('button', { name: 'Widgets' }).click()
await yaml.waitFor()
const afterArrange = await yaml.inputValue()
const sliderBlock = (text) => {
  const parts = text.split(/(?=^- )/m)
  return parts.find((part) => part.includes('variable: density')) || ''
}

const report = {
  sessionId: sessionId || null,
  draftAfterApplyHasEdits: hasEdits(afterApply),
  directReadHasEdits: hasEdits(direct),
  draftAfterArrangeHasEdits: hasEdits(afterArrange),
  interfaceSliders: interfaceState,
  sliderAfterApply: sliderBlock(afterApply),
  sliderAfterArrange: sliderBlock(afterArrange),
  applyResponseHasEdits: traffic.filter((row) => row.kind === 'res' && row.op === 'SetWidgetYAML').map((row) => row.hasEdits),
  widgetReads: traffic.filter((row) => row.kind === 'res' && row.op === 'WidgetYAML').map((row) => ({
    hasEdits: row.hasEdits,
    hasDensity: row.hasDensity,
  })),
  methods: [...new Set(traffic.filter((row) => row.kind === 'req').map((row) => `${row.method} ${row.op}`))],
}
console.log(JSON.stringify(report, null, 2))
await browser.close()
const ifaceOk = interfaceState.some((row) => row.label === 'tree density' && row.min === '5' && row.max === '80')
const viewOk = afterArrange.includes('width: 500') && afterArrange.includes('height: 420')
if (!report.draftAfterArrangeHasEdits || !report.directReadHasEdits || !ifaceOk || !viewOk) process.exit(1)
