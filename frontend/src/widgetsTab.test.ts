import assert from 'node:assert/strict'
import { test } from 'node:test'
import { mainTabLabel, visibleMainTabs } from './dynamics.ts'
import {
  acceptWidgetYAML,
  beginWidgetFetch,
  noteDraftApplied,
  noteDraftTyped,
  noteGridChange,
  noteTabSwitch,
  presentWidgetError,
  settleWidgetApply,
  settleWidgetYAML,
  widgetsApplyEnabled,
  widgetsLockedMessage,
} from './widgetsTab.ts'

test('Widgets sits next to Code', () => {
  assert.deepEqual(visibleMainTabs(false).map(mainTabLabel), ['Interface', 'World', 'Info', 'Code', 'Widgets'])
  assert.deepEqual(visibleMainTabs(true).map(mainTabLabel), [
    'Interface',
    'World',
    'Info',
    'Code',
    'Widgets',
    'Dynamics',
  ])
})

test('a rejected YAML edit keeps the draft and names the problem', () => {
  const draft = 'kind: slider\nmax: wide\n'
  const bad = settleWidgetYAML(draft, { ok: false, error: 'a value has the wrong type' })
  assert.equal(bad.draft, draft)
  assert.match(bad.error ?? '', /wrong type/)
  const good = settleWidgetYAML(draft, { ok: true, spec: 'kind: slider\nmax: 80\n' })
  assert.equal(good.draft, 'kind: slider\nmax: 80\n')
  assert.equal(good.error, null)
})

test('Apply is locked while go is running', () => {
  assert.equal(widgetsApplyEnabled(true, false), true)
  assert.equal(widgetsApplyEnabled(true, true), false)
  assert.equal(widgetsApplyEnabled(false, false), false)
  assert.equal(widgetsLockedMessage, 'Stop the model before changing the widgets.')
})

test('a parse error keeps the draft and quotes the line', () => {
  const draft = 'GRAPHICS-WINDOW\n0\n0\n'
  const rejected = settleWidgetApply(draft, {
    ok: false,
    error: 'line 1: view has an empty world',
    widgetText: 'old',
  })
  assert.equal(rejected.widgetText, draft)
  assert.match(presentWidgetError(rejected.error!, draft), /view has an empty world/)
  assert.match(presentWidgetError(rejected.error!, draft), /1 \| GRAPHICS-WINDOW/)
})

test('an applied edit survives arrange, a grid change, and a tab switch', () => {
  let generation = 0
  const first = beginWidgetFetch(generation)
  generation = first
  let state = noteDraftTyped('edited x')
  state = noteDraftApplied('applied x')
  const arrangedFetch = beginWidgetFetch(generation)
  generation = arrangedFetch
  state = acceptWidgetYAML(state, first, generation, 'original')
  assert.equal(state.text, 'applied x')
  state = noteDraftApplied('arranged')
  state = acceptWidgetYAML(state, arrangedFetch, generation, 'arranged')
  assert.equal(state.text, 'arranged')
  state = noteGridChange(state)
  state = noteTabSwitch(state)
  assert.equal(state.text, 'arranged')
  assert.equal(state.dirty, false)
  state = noteDraftTyped('still typing')
  const later = beginWidgetFetch(generation)
  generation = later
  state = acceptWidgetYAML(state, later, generation, 'arranged')
  assert.equal(state.text, 'still typing')
  assert.equal(state.dirty, true)
})

test('a successful apply keeps the edited interface text', () => {
  const draft = '<widgets></widgets>'
  const applied = settleWidgetApply(draft, { ok: true, widgetText: draft })
  assert.equal(applied.widgetText, draft)
  assert.equal(applied.error, null)
})
