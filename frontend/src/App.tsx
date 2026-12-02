import { useCallback, useEffect, useRef, useState } from 'react'
import { AuthMenu, AuthScreens, claimWorkspace, ensureWorkspaces } from './AuthChrome'
import { authControls, closePanel, freshSessionNavigation, leaveEndsSession, modelLocked, nextAuthView, preferredWorkspace, pushPanel, type AuthStatus, type AuthView } from './auth'
import type { DragEvent, FormEvent } from 'react'
import { useMutation, useQuery, useSubscription } from 'urql'
import {
  CreateSession,
  Frames,
  Go,
  LibraryQuery,
  LoadModel,
  LoadModelFile,
  LoadModelSource,
  ModelsQuery,
  client,
  PressButton,
  RunCommand,
  SetChooser,
  SetCode,
  SetWidgetYAML,
  WidgetYAML,
  SetDynamics,
  SetDynamicsDt,
  SetInput,
  SetSlider,
  SetFrameRate,
  SetSpeed,
  SetViewUpdates,
  SetSwitch,
  SetWorld,
  SetSeedOverride,
  GenerateRngSeed,
  SessionQuery,
  Setup,
  Step,
  Stop,
  WorldSettingsQuery,
  hasProcedure,
  isDisconnectError,
  onConnection,
  reportDisconnect,
  type LibraryEntry,
  type LibraryListing,
} from './api'
import { monitorLines, monitorSwatch } from './monitorLines'
import { playFrameSounds, silenceSounds } from './sound'
import type { Frame, PlotView, SessionInfo, SystemDynamics, Widget, WorldView } from './types'
import { viewUpdateChoices, viewUpdatesFromModel, type ViewUpdates } from './viewUpdates'
import { acceptWidgetYAML, noteDraftApplied, noteDraftTyped, settleWidgetYAML, widgetsApplyEnabled, widgetsLockedMessage } from './widgetsTab'
import {
  dynamicsApplyEnabled,
  dynamicsDefinitionReadOnly,
  dynamicsErrorTitle,
  definitionDt,
  dtApplyBlocked,
  dynamicsLockedMessage,
  generatedProceduresReadOnly,
  hasSystemDynamics,
  mainTabLabel,
  presentDynamicsError,
  replaceDefinitionDt,
  settleDynamicsApply,
  showWorldDt,
  tabAfterModelLoad,
  visibleMainTabs,
  worldDtError,
  worldDtHelp,
  type MainTab,
} from './dynamics'
import { InfoView } from './InfoTab'
import { LibraryBrowser } from './LibraryBrowser'
import { parentFolder, readLastModelPath, writeLastModelPath } from './libraryMemory'
import { modelLabel, modelOptions, modelSelectValue } from './modelList'
import { readSeedOverride, rngSeedError, rngSeedForApply, seedControlState, writeSeedOverride } from './rngSeed'
import { BoundInspector, ViewInput } from './Inspector'
import { PopoutRoot, PopoutSlot } from './PopoutView'
import { bindSessionEnd, bindSessionHeartbeat, clearStoredSession, postSessionEnd, postSessionHeartbeat, presentCreateSessionError, readStoredSession, sessionMark, writeStoredSession } from './sessionLife'
import { worldGeometryChanged, worldSizeLockedMessage } from './runLock'

import { PlotCard, absorbPlots, type PlotSeries } from './PlotWidget'
import { HSplit, VSplit, commandStorageKey, sidebarStorageKey, useStoredSize } from './split'
import { GridControl, InterfaceCanvas, LayoutToggle } from './InterfaceCanvas'
import { arrangeWidgetDocument, geometryUsable, layoutForModel, layoutPaneWidth, readGridSpacing, readLayoutChoice, resolveLayout, snapWidgetYAML, writeGridSpacing, writeLayoutChoice, type GridSpacing, type LayoutChoice } from './interfaceLayout'

type CreateResult = { createSession: SessionInfo }
type LoadResult = { loadModel: SessionInfo }
type FileResult = { loadModelFile: SessionInfo }
type SourceResult = { loadModelSource: SessionInfo }
type LibraryResult = { library: LibraryListing }
type CodeResult = { setCode: { ok: boolean; error: string | null; session?: { procedures: string[] } } }
type WidgetYAMLResult = { setWidgetYaml: { ok: boolean; error: string | null; spec: string | null } }
type DynamicsApply = {
  setDynamics: {
    ok: boolean
    error: string | null
    session?: { procedures: string[]; dynamics: SystemDynamics | null }
  }
}
type DynamicsDtResult = {
  setDynamicsDt: {
    ok: boolean
    error: string | null
    session?: { procedures: string[]; dynamics: SystemDynamics | null }
  }
}
type CommandResult = { runCommand: { ok: boolean; output: string | null; error: string | null } }

export function App() {
  const [models] = useQuery<{ models: string[] }>({ query: ModelsQuery })
  const [, createSession] = useMutation<CreateResult>(CreateSession)
  const [, loadModel] = useMutation<LoadResult>(LoadModel)
  const [, loadModelFile] = useMutation<FileResult>(LoadModelFile)
  const [, loadModelSource] = useMutation<SourceResult>(LoadModelSource)
  const [, setCodeMut] = useMutation<CodeResult>(SetCode)
  const [, setWidgetYamlMut] = useMutation<WidgetYAMLResult>(SetWidgetYAML)
  const [, setDynamicsMut] = useMutation<DynamicsApply>(SetDynamics)
  const [, setDtMut] = useMutation<DynamicsDtResult>(SetDynamicsDt)
  const [, runCommand] = useMutation<CommandResult>(RunCommand)
  const [, setupMut] = useMutation(Setup)
  const [, goMut] = useMutation(Go)
  const [, stopMut] = useMutation(Stop)
  const [, stepMut] = useMutation(Step)
  const [, pressMut] = useMutation(PressButton)
  const [, speedMut] = useMutation(SetSpeed)
  const [, frameRateMut] = useMutation(SetFrameRate)
  const [, viewUpdatesMut] = useMutation(SetViewUpdates)
  const [, sliderMut] = useMutation(SetSlider)
  const [, switchMut] = useMutation(SetSwitch)
  const [, chooserMut] = useMutation(SetChooser)
  const [, inputMut] = useMutation(SetInput)
  const [, setWorldMut] = useMutation(SetWorld)
  const [, setSeedOverrideMut] = useMutation(SetSeedOverride)
  const [, generateSeedMut] = useMutation<{ generateRngSeed: string }>(GenerateRngSeed)

  const [sessionId, setSessionId] = useState<string | null>(null)
  const sessionIdRef = useRef<string | null>(null)
  sessionIdRef.current = sessionId
  const signedInRef = useRef(false)
  const [modelName, setModelName] = useState('fire.nlogo')
  const [procedures, setProcedures] = useState<string[]>([])
  const [code, setCode] = useState('')
  const appliedCode = useRef('')
  const [widgetText, setWidgetText] = useState('')
  const [widgetDraft, setWidgetDraft] = useState('')
  const widgetDirty = useRef(false)
  const widgetFetch = useRef(0)
  const layoutLoad = useRef(0)
  const [widgetError, setWidgetError] = useState<string | null>(null)
  const [dynamics, setDynamics] = useState<SystemDynamics | null>(null)
  const [definition, setDefinition] = useState('')
  const [dynamicsError, setDynamicsError] = useState<string | null>(null)
  const [info, setInfo] = useState('')
  const [modelDir, setModelDir] = useState<string | null>(null)
  const [notes, setNotes] = useState<string[]>([])
  const [frame, setFrame] = useState<Frame | null>(null)
  const [tab, setTab] = useState<MainTab>('interface')
  const [sidebarW, setSidebarW] = useStoredSize(sidebarStorageKey, 300)
  const [layoutChoice, setLayoutChoice] = useState<LayoutChoice>(() => readLayoutChoice())
  const [grid, setGrid] = useState<GridSpacing>(() => readGridSpacing())
  const [arrangeAsk, setArrangeAsk] = useState(false)
  const [paneWidth, setPaneWidth] = useState(() => (typeof window === 'undefined' ? 1200 : window.innerWidth))
  const interfaceRef = useRef<HTMLDivElement>(null)
  const [commandH, setCommandH] = useStoredSize(commandStorageKey, 58)
  const [worldDirty, setWorldDirty] = useState(false)
  const [leaveTo, setLeaveTo] = useState<MainTab | null>(null)
  const [leaving, setLeaving] = useState(false)
  const applyWorldRef = useRef<(() => Promise<boolean>) | null>(null)
  const flushSeedRef = useRef<(() => Promise<string | null>) | null>(null)
  const onWorldDirty = useCallback((dirty: boolean) => setWorldDirty(dirty), [])
  const registerWorldApply = useCallback((apply: (() => Promise<boolean>) | null) => {
    applyWorldRef.current = apply
  }, [])
  const registerFlushSeed = useCallback((flush: (() => Promise<string | null>) | null) => {
    flushSeedRef.current = flush
  }, [])
  const [banner, setBanner] = useState<string | null>(null)
  const [online, setOnline] = useState(true)
  const [compileError, setCompileError] = useState<string | null>(null)
  const [command, setCommand] = useState('')
  const [commandError, setCommandError] = useState<string | null>(null)
  const [active, setActive] = useState<number | null>(null)
  const [booting, setBooting] = useState(true)
  const [authStatus, setAuthStatus] = useState<AuthStatus | null>(null)
  signedInRef.current = Boolean(authStatus?.user)
  const [history, setHistory] = useState<AuthView[]>(['app'])
  const authView = history[history.length - 1] ?? 'app'
  const [outputText, setOutputText] = useState('')
  const [dropping, setDropping] = useState(false)
  const logRef = useRef<HTMLPreElement>(null)
  const outputState = useRef({ epoch: -1, seq: 0, lines: [] as string[], partial: '' })
  const plotState = useRef<PlotSeries>({})
  const [plotSeries, setPlotSeries] = useState<PlotSeries>({})
  const resetPlots = () => {
    plotState.current = {}
    setPlotSeries({})
  }
  const fileRef = useRef<HTMLInputElement>(null)
  const [library, setLibrary] = useState<LibraryListing | null>(null)
  const [libraryError, setLibraryError] = useState<string | null>(null)
  const [libraryLoading, setLibraryLoading] = useState(false)

  const modelTitle = interfaceModelTitle(modelName)
  const sessionChip = sessionMark(sessionId)
  useEffect(() => {
    document.title = `${modelTitle} - GoNetLogo`
  }, [modelTitle])

  useEffect(() => onConnection(setOnline), [])
  useEffect(() => {
    if (models.error) reportDisconnect(models.error.message)
  }, [models.error])

  const [settingsQ] = useQuery<{ worldSettings: WorldView }>({
    query: WorldSettingsQuery,
    variables: { id: sessionId ?? '' },
    pause: !sessionId,
  })
  const seedPrefFor = useRef<string | null>(null)
  const worldReady = Boolean(frame?.world || settingsQ.data?.worldSettings)
  const serverOverride = (frame?.world ?? settingsQ.data?.worldSettings)?.seedOverride === true
  useEffect(() => {
    if (!sessionId || !worldReady) return
    if (seedPrefFor.current === sessionId) return
    seedPrefFor.current = sessionId
    const want = readSeedOverride()
    if (want === serverOverride) return
    void setSeedOverrideMut({ id: sessionId, on: want })
  }, [sessionId, worldReady, serverOverride, setSeedOverrideMut])

  useEffect(() => {
    if (sessionId) writeStoredSession(sessionId)
  }, [sessionId])

  useEffect(() => bindSessionEnd(window, () => {
    if (!leaveEndsSession(signedInRef.current)) return null
    return sessionIdRef.current
  }, (id) => {
    postSessionEnd(id)
  }), [])

  useEffect(() => bindSessionHeartbeat(() => sessionIdRef.current, (id) => {
    void postSessionHeartbeat(id)
  }), [sessionId])

  useEffect(() => {
    let cancel = false
    void fetch('/auth/status')
      .then(async (res) => {
        if (!res.ok) throw new Error('auth status')
        return res.json() as Promise<AuthStatus>
      })
      .then((status) => {
        if (!cancel) setAuthStatus(status)
      })
      .catch(() => {
        if (!cancel) setAuthStatus({ provider: 'none', requireLogin: false, allowAnonymous: true, user: null })
      })
    return () => {
      cancel = true
    }
  }, [])

  const claimed = useRef('')
  useEffect(() => {
    const id = sessionId
    const userId = authStatus?.user?.userId
    if (!id || !userId) return
    const key = userId + ':' + id
    if (claimed.current === key) return
    claimed.current = key
    void claimWorkspace(id).catch(() => {
      if (claimed.current === key) claimed.current = ''
    })
  }, [sessionId, authStatus])

  const bootGate = authStatus === null ? 'wait' : modelLocked(authStatus) ? 'locked' : 'go'
  const signedInID = authStatus?.user?.userId ?? ''
  // anon and each signed-in user boot separately. Logging in must not keep
  // using a model session that was opened with no account.
  const bootedFor = useRef('')
  useEffect(() => {
    if (bootGate !== 'go') return
    const who = signedInID || 'anon'
    if (bootedFor.current === who) return
    bootedFor.current = who
    let cancel = false
    const adopt = (info: SessionInfo) => {
      silenceSounds()
      setSessionId(info.id)
      setModelName(info.modelName)
      appliedCode.current = info.code
      setCode(info.code)
      setWidgetText(info.widgetText ?? '')
      setWidgetError(null)
      setInfo(info.info ?? '')
      setModelDir(info.modelDir ?? null)
      setNotes(info.notes ?? [])
      setProcedures(info.procedures ?? [])
      rememberDynamics(info.dynamics ?? null)
    }
    ;(async () => {
      // A signed-in account always owns at least one model session. Ensure
      // asks the server, which counts only this user, then we show that session.
      if (signedInID) {
        const stored = readStoredSession()
        let ensured
        try {
          ensured = await ensureWorkspaces(stored || sessionIdRef.current || '')
        } catch (err) {
          if (!cancel) {
            setBanner(err instanceof Error ? err.message : 'Could not open your model session.')
            setBooting(false)
          }
          return
        }
        if (cancel) return
        const pick = preferredWorkspace(stored, ensured.workspaces)
        if (!pick) {
          setBanner('Could not open your model session.')
          setBooting(false)
          return
        }
        const looked = await client.query<{ session: SessionInfo | null }>(SessionQuery, { id: pick.id }).toPromise()
        if (cancel) return
        if (!looked.data?.session) {
          setBanner('Could not open your model session.')
          setBooting(false)
          return
        }
        adopt(looked.data.session)
        if (ensured.createdId === pick.id) {
          await speedMut({ id: pick.id, speed: 50 })
          await autoSetup(pick.id, looked.data.session.procedures)
          const go = await goMut({ id: pick.id })
          if (go.error && !reportDisconnect(go.error.message)) setBanner(go.error.message)
          else setActive(foreverIndex(looked.data.session.widgets))
        }
        if (!cancel) setBooting(false)
        return
      }
      // A reload of this tab keeps the id in sessionStorage. Reattach
      // instead of creating another interpreter, so the grace timer the
      // previous page's beacon started is cancelled by the frames subscription.
      const stored = readStoredSession()
      if (stored) {
        let keep = !signedInID
        if (signedInID) {
          try {
            await claimWorkspace(stored)
            const listed = await fetch('/auth/workspaces', { credentials: 'same-origin' })
            const body = await listed.json() as { workspaces?: { id: string; status: string }[] }
            const row = (body.workspaces ?? []).find((item) => item.id === stored)
            keep = !!row && row.status !== 'ending'
          } catch {
            keep = false
          }
        }
        if (keep) {
          const looked = await client.query<{ session: SessionInfo | null }>(SessionQuery, { id: stored }).toPromise()
          if (cancel) return
          if (looked.data?.session) {
            adopt(looked.data.session)
            setBooting(false)
            return
          }
          if (looked.error && !signedInID) {
            const message = looked.error.message
            if (!reportDisconnect(message)) setBanner(message)
            setBooting(false)
            return
          }
        }
        clearStoredSession()
      }
      if (cancel) return
      const created = await createSession({ model: 'fire.nlogo' })
      if (cancel) return
      if (created.error || !created.data) {
        const message = presentCreateSessionError(created.error?.message)
        if (!reportDisconnect(message)) setBanner(message)
        setBooting(false)
        return
      }
      const info = created.data.createSession
      adopt(info)
      await speedMut({ id: info.id, speed: 50 })
      await autoSetup(info.id, info.procedures)
      const go = await goMut({ id: info.id })
      if (go.error && !reportDisconnect(go.error.message)) setBanner(go.error.message)
      else setActive(foreverIndex(info.widgets))
      if (!cancel) setBooting(false)
    })()
    return () => {
      cancel = true
    }
    // Boot again when a different person signs in, so the model is theirs.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [bootGate, signedInID])

  useEffect(() => {
    const el = logRef.current
    if (el) el.scrollTop = el.scrollHeight
  }, [frame?.log])

  useEffect(() => {
    if (!frame?.running) {
      if (frame) setActive(null)
      return
    }
    // A reloaded tab learns which forever button is down from the frame.
    setActive((cur) => (cur == null ? foreverIndex(frame.widgets) : cur))
  }, [frame])

  useEffect(() => {
    if (tab === 'dynamics' && !hasSystemDynamics(dynamics)) setTab('interface')
  }, [tab, dynamics])

  async function onModel(name: string) {
    if (!sessionId || name === modelName) return
    setBanner(null)
    const res = await loadModel({ id: sessionId, model: name })
    if (res.error || !res.data) {
      const message = res.error?.message ?? 'Could not load that model'
      if (!reportDisconnect(message)) setBanner(message)
      return
    }
    const info = res.data.loadModel
    setModelName(info.modelName)
    appliedCode.current = info.code
    setCode(info.code)
    setWidgetText(info.widgetText ?? '')
    widgetDirty.current = false
    setWidgetDraft('')
    setWidgetError(null)
    setInfo(info.info ?? '')
    setModelDir(info.modelDir ?? null)
    setNotes(info.notes ?? [])
    setProcedures(info.procedures ?? [])
    rememberDynamics(info.dynamics ?? null)
    setCompileError(null)
    setActive(null)
    resetPlots()
    await arrangeLoaded3D(sessionId, info.world?.threeD === true)
    await autoSetup(sessionId, info.procedures)
  }

  async function onSetup() {
    if (!sessionId || !hasProcedure(procedures, 'setup')) return
    setBanner(null)
    const flushed = await flushSeedRef.current?.()
    if (flushed) {
      setBanner(flushed)
      return
    }
    const res = await setupMut({ id: sessionId })
    if (res.error && !reportDisconnect(res.error.message)) setBanner(res.error.message)
  }

  async function onGo() {
    if (!sessionId) return
    setBanner(null)
    if (frame?.running) {
      const res = await stopMut({ id: sessionId })
      if (res.error && !reportDisconnect(res.error.message)) setBanner(res.error.message)
      setActive(null)
      return
    }
    const res = await goMut({ id: sessionId })
    if (res.error && !reportDisconnect(res.error.message)) setBanner(res.error.message)
    else setActive(foreverIndex(frame?.widgets ?? []))
  }

  async function onStep() {
    if (!sessionId) return
    setBanner(null)
    const res = await stepMut({ id: sessionId })
    if (res.error && !reportDisconnect(res.error.message)) setBanner(res.error.message)
  }

  async function onPress(widget: Widget) {
    if (!sessionId) return
    setBanner(null)
    if (!widget.forever && widget.display.trim().toLowerCase() === 'setup') {
      const flushed = await flushSeedRef.current?.()
      if (flushed) {
        setBanner(flushed)
        return
      }
    }
    const res = await pressMut({ id: sessionId, index: widget.index })
    if (res.error) {
      if (!reportDisconnect(res.error.message)) setBanner(res.error.message)
      return
    }
    if (widget.forever) {
      setActive((cur) => (cur === widget.index ? null : widget.index))
    }
  }

  const worldKey = worldGeometryKey(frame)
  const reloadWidgetYAML = useCallback((id: string) => {
    const gen = ++widgetFetch.current
    return client.query<{ widgetYaml: string }>(WidgetYAML, { id }, { requestPolicy: 'network-only' }).toPromise().then((res) => {
      if (gen !== widgetFetch.current) return
      if (res.error) {
        setWidgetError(res.error.message.replace(/^\[GraphQL\]\s*/i, '').trim())
        return
      }
      // A fetch that started before an apply, or a draft the user typed,
      // must not put the previous document back.
      setWidgetDraft((current) => acceptWidgetYAML(
        { text: current, dirty: widgetDirty.current },
        gen,
        widgetFetch.current,
        res.data?.widgetYaml ?? '',
      ).text)
      if (!widgetDirty.current) setWidgetError(null)
    })
  }, [])
  useEffect(() => {
    if (!sessionId) return
    // The query is keyed only by session id. World bounds, patch size,
    // and wrapping are part of the view widget, so a resize reloads it.
    // Tab switches and the grid control do not.
    void reloadWidgetYAML(sessionId)
  }, [sessionId, modelName, widgetText, worldKey, reloadWidgetYAML])

  async function applyWidgets() {
    if (!sessionId || !widgetsApplyEnabled(true, frame?.running ?? false)) return
    // A load's arrange must not save over an edit the user just applied.
    layoutLoad.current += 1
    const res = await setWidgetYamlMut({ id: sessionId, yaml: snapWidgetYAML(widgetDraft, grid) })
    if (res.error) {
      setWidgetError(res.error.message.replace(/^\[GraphQL\]\s*/i, '').trim())
      return
    }
    const applied = res.data?.setWidgetYaml
    const settled = settleWidgetYAML(widgetDraft, {
      ok: applied?.ok ?? false,
      error: applied?.error,
      spec: applied?.spec,
    })
    if (applied?.ok) {
      const fresh = noteDraftApplied(settled.draft)
      widgetDirty.current = fresh.dirty
      setWidgetDraft(fresh.text)
      void reloadWidgetYAML(sessionId)
    } else {
      setWidgetDraft(settled.draft)
    }
    setWidgetError(settled.error)
  }

  async function applyCode() {
    if (!sessionId) return
    const res = await setCodeMut({ id: sessionId, code })
    if (res.error) {
      setCompileError(presentCompileError(res.error.message, code))
      return
    }
    const message = res.data?.setCode.error
    setCompileError(message ? presentCompileError(message, code) : null)
    if (res.data?.setCode.ok) appliedCode.current = code
    const nextProcedures = res.data?.setCode.session?.procedures
    if (res.data?.setCode.ok && nextProcedures) setProcedures(nextProcedures)
  }

  async function downloadModel() {
    if (!sessionId) return
    if (code !== appliedCode.current) {
      const proceed = window.confirm('The Code tab has edits that have not been applied. The file will contain the last applied code.')
      if (!proceed) return
    }
    const res = await fetch('/graphql', {
      method: 'POST',
      headers: { 'content-type': 'application/json' },
      cache: 'no-store',
      credentials: 'same-origin',
      body: JSON.stringify({
        query: 'query ModelFile($id: ID!) { modelFile(sessionId: $id) { filename source } }',
        variables: { id: sessionId },
      }),
    })
    const body = await res.json() as { data?: { modelFile?: { filename: string; source: string } }; errors?: { message: string }[] }
    const file = body.data?.modelFile
    if (!res.ok || !file) {
      const message = body.errors?.[0]?.message ?? 'Could not download the model'
      if (!reportDisconnect(message)) setBanner(message)
      return
    }
    const blob = new Blob([file.source], { type: 'text/plain;charset=utf-8' })
    const link = document.createElement('a')
    link.href = URL.createObjectURL(blob)
    link.download = file.filename
    link.click()
    URL.revokeObjectURL(link.href)
  }

  function rememberDynamics(next: SystemDynamics | null) {
    setDynamics(next)
    setDefinition(next?.definition ?? '')
    setDynamicsError(null)
    setTab((cur) => tabAfterModelLoad(cur, hasSystemDynamics(next)))
  }

  async function applyDynamics() {
    if (!sessionId || !dynamicsApplyEnabled(true, frame?.running ?? false)) return
    const res = await setDynamicsMut({ id: sessionId, definition })
    if (res.error) {
      const message = res.error.message.replace(/^\[GraphQL\]\s*/i, '').trim()
      if (!reportDisconnect(message)) setDynamicsError(message)
      return
    }
    const applied = res.data?.setDynamics
    if (!applied) {
      setDynamicsError('Could not apply')
      return
    }
    const settled = settleDynamicsApply(definition, {
      ok: applied.ok,
      error: applied.error,
      definition: applied.session?.dynamics?.definition ?? null,
    })
    setDefinition(settled.definition)
    setDynamicsError(settled.error)
    if (applied.session) setDynamics(applied.session.dynamics)
    if (applied.ok && applied.session?.procedures) setProcedures(applied.session.procedures)
  }

  async function openSource(filename: string, source: string) {
    if (!sessionId) return
    setBanner(null)
    const res = await loadModelSource({ id: sessionId, filename, source })
    if (res.error || !res.data) {
      setCompileError(presentCompileError(res.error?.message ?? 'Could not open that model', source, filename))
      return
    }
    const info = res.data.loadModelSource
    setModelName(info.modelName)
    appliedCode.current = info.code
    setCode(info.code)
    setWidgetText(info.widgetText ?? '')
    widgetDirty.current = false
    setWidgetDraft('')
    setWidgetError(null)
    setInfo(info.info ?? '')
    setModelDir(info.modelDir ?? null)
    setNotes(info.notes ?? [])
    setProcedures(info.procedures ?? [])
    rememberDynamics(info.dynamics ?? null)
    setCompileError(null)
    setActive(null)
    resetPlots()
    await arrangeLoaded3D(sessionId, info.world?.threeD === true)
    await autoSetup(sessionId, info.procedures)
  }

  async function onPickFile(file: File | undefined) {
    if (!file) return
    if (!sessionId) {
      setBanner('The session is still opening')
      return
    }
    if (!/\.nlogo(x3d|x|3d)?$/i.test(file.name)) {
      setCompileError(`Open a .nlogo, .nlogox, .nlogo3d, or .nlogox3d file. ${file.name} is not one of those.`)
      return
    }
    let text: string
    try {
      text = await file.text()
    } catch (err) {
      setCompileError(err instanceof Error ? err.message : 'Could not read that file')
      return
    }
    await openSource(file.name, text)
  }

  async function queryLibrary(path: string | null) {
    const res = await client.query<LibraryResult>(LibraryQuery, { path }, { requestPolicy: 'network-only' }).toPromise()
    if (res.error || !res.data) {
      const message = (res.error?.message ?? 'Could not list models').replace(/^\[GraphQL\]\s*/i, '').trim()
      return { listing: null as LibraryListing | null, message, disconnect: reportDisconnect(message) }
    }
    return { listing: res.data.library, message: null as string | null, disconnect: false }
  }

  async function openLibrary() {
    if (!sessionId) return
    setLibraryLoading(true)
    setLibraryError(null)
    const last = readLastModelPath()
    const folder = last == null ? null : parentFolder(last)
    let result = await queryLibrary(folder)
    if (result.disconnect) {
      setLibraryLoading(false)
      return
    }
    // A saved folder that is gone falls back to the usual library root.
    if (folder != null && (result.message || !result.listing?.available)) {
      result = await queryLibrary(null)
      if (result.disconnect) {
        setLibraryLoading(false)
        return
      }
    }
    setLibraryLoading(false)
    if (!result.listing?.available) {
      fileRef.current?.click()
      return
    }
    if (result.message) setLibraryError(result.message)
    if (result.listing) setLibrary(result.listing)
  }

  async function openLibraryPath(path: string) {
    setLibraryLoading(true)
    setLibraryError(null)
    const result = await queryLibrary(path)
    setLibraryLoading(false)
    if (result.disconnect) return
    if (result.message) {
      setLibraryError(result.message)
      return
    }
    if (result.listing) setLibrary(result.listing)
  }

  function applyOpenedModel(info: SessionInfo) {
    silenceSounds()
    setModelName(info.modelName)
    appliedCode.current = info.code
    setCode(info.code)
    setWidgetText(info.widgetText ?? '')
    widgetDirty.current = false
    setWidgetDraft('')
    setWidgetError(null)
    setInfo(info.info ?? '')
    setModelDir(info.modelDir ?? null)
    setNotes(info.notes ?? [])
    setProcedures(info.procedures ?? [])
    rememberDynamics(info.dynamics ?? null)
    setCompileError(null)
    setActive(null)
    resetPlots()
    setLibrary(null)
    setLibraryError(null)
  }

  async function claimCurrentSession(): Promise<void> {
    const id = sessionIdRef.current
    if (!id) return
    try {
      await claimWorkspace(id)
    } catch {
      // The account list still loads. A later heartbeat attaches the model.
    }
  }

  async function openWorkspace(id: string): Promise<string | null> {
    if (sessionIdRef.current === id) {
      setHistory(['app'])
      return null
    }
    const looked = await client.query<{ session: SessionInfo | null }>(SessionQuery, { id }).toPromise()
    if (looked.error) {
      const message = looked.error.message.replace(/^\[GraphQL\]\s*/i, '').trim()
      return message || 'Could not open that session.'
    }
    const info = looked.data?.session
    if (!info) return 'That session has ended.'
    setFrame(null)
    setOutputText('')
    outputState.current = { epoch: -1, seq: 0, lines: [], partial: '' }
    setSessionId(info.id)
    applyOpenedModel(info)
    writeStoredSession(info.id)
    setBanner(null)
    setCommandError(null)
    setHistory(['app'])
    return null
  }

  async function openLibraryFile(entry: LibraryEntry) {
    if (!sessionId) return
    setLibraryError(null)
    setBanner(null)
    const res = await loadModelFile({ id: sessionId, path: entry.path })
    if (res.error || !res.data) {
      const message = (res.error?.message ?? 'Could not open that model').replace(/^\[GraphQL\]\s*/i, '').trim()
      if (reportDisconnect(message)) return
      setLibraryError(message)
      setCompileError(presentCompileError(message, ''))
      return
    }
    const info = res.data.loadModelFile
    writeLastModelPath(entry.path)
    applyOpenedModel(info)
    await arrangeLoaded3D(sessionId, info.world?.threeD === true)
    await autoSetup(sessionId, info.procedures)
  }

  async function onCommand(event: FormEvent) {
    event.preventDefault()
    if (!sessionId || !command.trim()) return
    const res = await runCommand({ id: sessionId, text: command })
    if (res.error) {
      if (!reportDisconnect(res.error.message)) setCommandError(res.error.message)
      return
    }
    setCommandError(res.data?.runCommand.error ?? null)
    if (res.data?.runCommand.ok) setCommand('')
  }

  async function onWorld(next: WorldView, dt: string | null) {
    if (!sessionId) return 'No session'
    // Size, wrapping, and patch size rebuild the grid. Leave that locked
    // while go is running and say so, instead of stopping and then racing
    // the tick that is still inside the interpreter. A new RNG seed is
    // random-seed: it applies during the run and does not call setup.
    // dt recompiles the diagram, so it is locked the same way. An unchanged
    // dt does not block a seed-only apply.
    const running = frame?.running ?? false
    const geometryChanged = frame != null && worldGeometryChanged(next, frame.world)
    const serverDt = dynamics?.dt ?? null
    const dtChanged = dt != null && serverDt != null && dt.trim() !== serverDt.trim()
    if (running && geometryChanged) return worldSizeLockedMessage
    const dtLock = dtApplyBlocked(running, dtChanged)
    if (dtLock) return dtLock
    if (dtChanged) {
      const invalid = worldDtError(dt)
      if (invalid) return invalid
      const res = await setDtMut({ id: sessionId, dt: dt.trim() })
      if (res.error) {
        const message = res.error.message.replace(/^\[GraphQL\]\s*/i, '').trim()
        if (reportDisconnect(message)) return 'Server disconnected. Reconnecting…'
        return message || 'Could not apply dt'
      }
      const appliedDt = res.data?.setDynamicsDt
      if (!appliedDt?.ok) return appliedDt?.error ?? 'Could not apply dt'
      const saved = appliedDt.session?.dynamics
      if (saved) {
        setDynamics(saved)
        setDefinition((current) => replaceDefinitionDt(current, saved.dt))
      }
      if (appliedDt.session?.procedures) setProcedures(appliedDt.session.procedures)
    }
    const seedOnly = running && !geometryChanged
    const applied = await sendWorld(sessionId, next, setWorldMut)
    if (applied.message) return applied.message
    setProcedures(applied.procedures)
    if (seedOnly) return null
    return autoSetup(sessionId, applied.procedures)
  }

  async function onFlushSeed(seed: string): Promise<string | null> {
    if (!sessionId) return 'No session'
    const live = frame?.world ?? settingsQ.data?.worldSettings
    if (!live) return 'No world'
    const applied = await sendWorld(sessionId, { ...worldGeometry(live), rngSeed: seed, seedOverride: true }, setWorldMut)
    return applied.message
  }

  async function onSeedOverride(on: boolean): Promise<string | null> {
    if (!sessionId) return 'No session'
    writeSeedOverride(on)
    const res = await setSeedOverrideMut({ id: sessionId, on })
    const message = (res.error?.message ?? '').replace(/^\[GraphQL\]\s*/i, '').trim()
    if (reportDisconnect(message)) return 'Server disconnected. Reconnecting…'
    return message || null
  }

  async function onPopulateSeed(): Promise<{ seed: string | null; message: string | null }> {
    if (!sessionId) return { seed: null, message: 'No session' }
    const res = await generateSeedMut({ id: sessionId })
    const message = (res.error?.message ?? '').replace(/^\[GraphQL\]\s*/i, '').trim()
    if (reportDisconnect(message)) return { seed: null, message: 'Server disconnected. Reconnecting…' }
    if (message) return { seed: null, message }
    const seed = res.data?.generateRngSeed ?? ''
    if (rngSeedError(seed)) return { seed: null, message: 'Could not generate an RNG seed' }
    return { seed, message: null }
  }

  async function autoSetup(id: string, procedures: readonly string[] | undefined): Promise<string | null> {
    if (!hasProcedure(procedures, 'setup')) return null
    const setup = await setupMut({ id })
    if (reportDisconnect(setup.error?.message)) return 'Server disconnected. Reconnecting…'
    if (setup.error) {
      setBanner(setup.error.message)
      return setup.error.message
    }
    return null
  }

  async function startFreshSession(): Promise<string | null> {
    const created = await createSession({ model: 'fire.nlogo' })
    if (created.error || !created.data) {
      return presentCreateSessionError(created.error?.message)
    }
    const info = created.data.createSession
    const opened = freshSessionNavigation(info.id)
    if (opened.action === 'error') return opened.reason
    setFrame(null)
    setOutputText('')
    outputState.current = { epoch: -1, seq: 0, lines: [], partial: '' }
    setSessionId(info.id)
    applyOpenedModel(info)
    writeStoredSession(info.id)
    setBanner(null)
    setCommandError(null)
    await speedMut({ id: info.id, speed: 50 })
    const setupProblem = await autoSetup(info.id, info.procedures)
    if (setupProblem && !reportDisconnect(setupProblem)) setBanner(setupProblem)
    const go = await goMut({ id: info.id })
    if (go.error) {
      const message = go.error.message.replace(/^\[GraphQL\]\s*/i, '').trim()
      if (!reportDisconnect(message)) setBanner(message || 'Could not start go.')
    } else {
      setActive(foreverIndex(info.widgets))
    }
    setHistory(['app'])
    return null
  }

  function requestTab(next: MainTab) {
    if (next === tab) return
    if (tab === 'world' && worldDirty) {
      setLeaveTo(next)
      return
    }
    setTab(next)
  }

  async function applyAndLeave() {
    if (!leaveTo || leaving) return
    setLeaving(true)
    const ok = (await applyWorldRef.current?.()) ?? false
    setLeaving(false)
    if (!ok) {
      setLeaveTo(null)
      return
    }
    const next = leaveTo
    setLeaveTo(null)
    setTab(next)
  }

  const onFrame = useCallback((next: Frame) => {
    playFrameSounds(next.sounds)
    absorbOutput(outputState.current, next, setOutputText)
    const plots = absorbPlots(plotState.current, next)
    if (plots !== plotState.current) {
      plotState.current = plots
      setPlotSeries(plots)
    }
    setFrame(next)
  }, [])

  const widgets = frame?.widgets ?? []
  const libraryNames = models.data?.models ?? []
  const menuModels = modelOptions(libraryNames, modelName)
  const goWidget = widgets.find((w) => w.kind === 'button' && w.display.toLowerCase() === 'go')
  const running = frame?.running ?? false
  const showDynamics = hasSystemDynamics(dynamics)
  // A non-SDM model never keeps the Dynamics tab on screen, even for the
  // render before the tab state catches up.
  const shownTab: MainTab = tab === 'dynamics' && !showDynamics ? 'interface' : tab
  useEffect(() => {
    if (shownTab !== 'interface') return
    const measure = () => {
      const viewport = window.visualViewport?.width ?? window.innerWidth
      setPaneWidth(layoutPaneWidth(interfaceRef.current?.clientWidth ?? 0, viewport))
    }
    measure()
    const observer = new ResizeObserver(measure)
    if (interfaceRef.current) observer.observe(interfaceRef.current)
    window.addEventListener('resize', measure)
    window.visualViewport?.addEventListener('resize', measure)
    return () => {
      observer.disconnect()
      window.removeEventListener('resize', measure)
      window.visualViewport?.removeEventListener('resize', measure)
    }
  }, [shownTab])
  const viewBox = frame
    ? { x: frame.world.viewX ?? 0, y: frame.world.viewY ?? 0, w: frame.world.viewWidth ?? 0, h: frame.world.viewHeight ?? 0 }
    : null
  const positionsUsable = geometryUsable(
    viewBox,
    widgets.map((w) => ({ x: w.x, y: w.y, w: w.width, h: w.height })),
  )
  const interfaceMode = resolveLayout(layoutChoice, paneWidth, positionsUsable, frame == null)
  const chooseLayout = (next: LayoutChoice) => {
    setLayoutChoice(next)
    writeLayoutChoice(next)
  }
  const chooseGrid = (next: GridSpacing) => {
    setGrid(next)
    writeGridSpacing(next)
  }
  async function readWidgetYAML(id: string) {
    const loaded = await client.query<{ widgetYaml: string }>(WidgetYAML, { id }, { requestPolicy: 'network-only' }).toPromise()
    if (loaded.error || !loaded.data) {
      const message = (loaded.error?.message ?? 'Could not read the widgets').replace(/^\[GraphQL\]\s*/i, '').trim()
      return { text: null as string | null, message }
    }
    return { text: loaded.data.widgetYaml, message: null as string | null }
  }

  async function commitWidgetYAML(id: string, yaml: string, honorDirty = false) {
    const res = await setWidgetYamlMut({ id, yaml })
    if (res.error) {
      setBanner(res.error.message.replace(/^\[GraphQL\]\s*/i, '').trim())
      return
    }
    const applied = res.data?.setWidgetYaml
    const settled = settleWidgetYAML(yaml, {
      ok: applied?.ok ?? false,
      error: applied?.error,
      spec: applied?.spec,
    })
    if (applied?.ok) {
      if (honorDirty && widgetDirty.current) {
        void reloadWidgetYAML(id)
      } else {
        const fresh = noteDraftApplied(settled.draft)
        widgetDirty.current = fresh.dirty
        setWidgetDraft(fresh.text)
        void reloadWidgetYAML(id)
      }
    } else if (!honorDirty || !widgetDirty.current) {
      setWidgetDraft(settled.draft)
    }
    setWidgetError(settled.error)
    if (settled.error) setBanner(settled.error)
  }

  // arrangeLoaded3D runs once for this load. A newer load cancels it, and
  // a draft the user has started typing is left alone. The arranged text
  // is saved through the same mutation as the Arrange button, so the
  // Widgets tab and the Interface show one layout.
  async function arrangeLoaded3D(id: string, is3D: boolean) {
    const gen = ++layoutLoad.current
    if (!is3D) return
    const loaded = await readWidgetYAML(id)
    if (gen !== layoutLoad.current) return
    if (loaded.text == null) {
      if (!reportDisconnect(loaded.message)) setBanner(loaded.message)
      return
    }
    const decided = layoutForModel(loaded.text, true, 'load')
    if (gen !== layoutLoad.current) return
    if (decided.error) {
      setBanner(decided.error)
      return
    }
    if (decided.text === loaded.text || widgetDirty.current) return
    const again = await readWidgetYAML(id)
    if (gen !== layoutLoad.current) return
    if (again.text == null) {
      if (!reportDisconnect(again.message)) setBanner(again.message)
      return
    }
    if (again.text !== loaded.text || widgetDirty.current) return
    await commitWidgetYAML(id, decided.text, true)
  }

  async function confirmArrange() {
    setArrangeAsk(false)
    if (!sessionId || !widgetsApplyEnabled(true, frame?.running ?? false)) return
    const loaded = await readWidgetYAML(sessionId)
    if (loaded.text == null) {
      setBanner(loaded.message)
      return
    }
    // loaded is the server's current document, not the copy from model
    // load. Arranging that older copy puts the original settings back.
    const written = arrangeWidgetDocument(loaded.text, grid)
    if (written.error) {
      setBanner(written.error)
      return
    }
    await commitWidgetYAML(sessionId, written.text)
  }
  const viewPending = booting && !frame ? <div className="loading">Opening the forest fire…</div> : null
  const viewMeta = frame
    ? `${frame.world.width} × ${frame.world.height}${(frame.world.depth ?? 1) > 1 ? ` × ${frame.world.depth}` : ''} patches · patch size ${frame.world.patchSize} · wrap ${frame.world.wrapX ? 'x' : '–'}${frame.world.wrapY ? ' y' : ''}`
    : modelName
  const widgetNodes = (fitted: boolean) =>
    widgets.map((w) => (
      <WidgetView
        key={`${modelName}-${w.index}`}
        widget={w}
        fitted={fitted}
        live={running && active === w.index}
        outputText={outputText}
        plot={plotFor(frame, w)}
        series={plotSeries}
        onPress={() => void onPress(w)}
        onSlider={(value) => sessionId && void sliderMut({ id: sessionId, index: w.index, value })}
        onSwitch={(on) => sessionId && void switchMut({ id: sessionId, index: w.index, on })}
        onChooser={(current) => sessionId && void chooserMut({ id: sessionId, index: w.index, current })}
        onInput={(text) => sessionId && void inputMut({ id: sessionId, index: w.index, text })}
      />
    ))
  const ticksLabel = frame?.ticksStarted && frame.ticks != null ? String(frame.ticks) : '—'
  const tpsLabel = frame?.running ? frame.tps.toFixed(1) : '—'
  const timerLabel = frame?.timer || '00:00.0'
  const dropLabel = frame ? String(frame.droppedFrames) : '—'
  const auth = authControls(authStatus)
  const view = nextAuthView(authStatus, authView)
  const showPanel = (next: AuthView) => setHistory((stack) => pushPanel(stack, next))
  const hidePanel = () => setHistory((stack) => closePanel(stack))
  return (
    <ViewInput sessionId={sessionId} inspections={frame?.inspections ?? []}>
    <PopoutRoot world={frame?.world ?? null}>
    <div className="app">
      <header className="topbar">
        <div className="topbar-left">
          <div className="brand">
            <strong>GoNetLogo</strong>
            <span>GraphQL client</span>
          </div>
          <label className="model-pick">
            <span>Models</span>
            <select
              className="model"
              aria-label="Models"
              value={modelSelectValue(menuModels, modelName)}
              disabled={!sessionId || menuModels.length === 0}
              onChange={(e) => void onModel(e.target.value)}
            >
            {menuModels.length === 0 && <option value="">Loading models…</option>}
            {menuModels.map((name) => (
              <option key={name} value={name}>
                {modelLabel(name)}
              </option>
            ))}
            </select>
          </label>
          <button
            className="open-model"
            type="button"
            disabled={!sessionId}
            onClick={() => void openLibrary()}
          >
            Open model…
          </button>
          <button
            className="open-model"
            type="button"
            disabled={!sessionId}
            title="Save the model, including applied code, widgets, the view, and the info tab"
            onClick={() => void downloadModel()}
          >
            Download
          </button>
          <input
            ref={fileRef}
            type="file"
            accept=".nlogo,.nlogox,.nlogo3d,.nlogox3d"
            aria-label="Open model file"
            hidden
            onChange={(e) => {
              const file = e.target.files?.[0]
              e.target.value = ''
              void onPickFile(file)
            }}
          />
          <div className="controls">
            <button
              className="act"
              type="button"
              disabled={!sessionId || !hasProcedure(procedures, 'setup')}
              title={sessionId && !hasProcedure(procedures, 'setup') ? 'This model has no setup procedure' : undefined}
              onClick={() => void onSetup()}
            >
              setup
            </button>
            <button
              className={running ? 'act stop' : 'act go'}
              type="button"
              disabled={!sessionId || (!running && (goWidget?.disabled ?? true))}
              onClick={() => void onGo()}
            >
              {running ? 'stop' : 'go'}
            </button>
            <button
              className="act step"
              type="button"
              disabled={!sessionId || (goWidget?.disabled ?? true)}
              onClick={() => void onStep()}
            >
              step
            </button>
          </div>
          <label className="speed">
            speed
            <input
              type="range"
              min={0}
              max={100}
              step={1}
              aria-label="Speed"
              value={frame?.speed ?? 50}
              disabled={!sessionId}
              onChange={(e) => {
                if (sessionId) void speedMut({ id: sessionId, speed: Number(e.target.value) })
              }}
            />
          </label>
          <div className="ticks tick-count" data-ticks={ticksLabel}>
            <span>ticks <b>{ticksLabel}</b></span>
          </div>
        </div>
        <div className="topbar-right">
          {auth.showAuth && authStatus && (
            <AuthMenu status={authStatus} view={view} onView={showPanel} />
          )}
          <div className="run-timer" data-timer={timerLabel}><b>{timerLabel}</b></div>
          <div
            className="ticks"
            data-tps={tpsLabel}
            data-dropped={dropLabel}
            data-running={running ? 'true' : 'false'}
          >
            <span>tps <b>{tpsLabel}</b></span>
            <span title={frame ? `${frame.publishedFps.toFixed(1)} published fps, ${frame.droppedSlow} slow` : undefined}>drop <b>{dropLabel}</b></span>
          </div>
        </div>
      </header>

      {sessionId && (
        <FrameBridge
          sessionId={sessionId}
          onFrame={onFrame}
          onError={(message) => {
            if (!reportDisconnect(message)) setBanner(message)
          }}
        />
      )}

      {!online && (
        <div className="banner reconnect" role="status">
          Server disconnected. Reconnecting…
        </div>
      )}
      {online && models.error && !isDisconnectError(models.error.message) && (
        <div className="banner">{models.error.message}</div>
      )}
      {online && banner && <div className="banner">{banner}</div>}
      {compileError && (
        <div className="compile-error" role="alert">
          <strong>{/line \d+/i.test(compileError) ? 'Compile error' : 'Could not load model'}</strong>
          <pre>{compileError}</pre>
        </div>
      )}

      <div className={view === 'app' ? 'model-slot' : 'model-slot is-hidden'} aria-hidden={view !== 'app'}>
      <VSplit
        trailingSize={commandH}
        onTrailingSize={setCommandH}
        minLeading={240}
        minTrailing={48}
        label="Resize command center"
        leading={
      <main className="stage">
        {shownTab === 'dynamics' ? (
          <section className="code-panel dynamics-panel" aria-label="System dynamics">
            <MainTabs tab={shownTab} showDynamics={showDynamics} onChange={requestTab} />
            <p className="dynamics-note">
              Stocks, flows, and converters. The dt line is the same value as on the World tab.
              A larger dt runs cycles faster, at an accuracy cost.
              Apply recompiles the model. The procedures below are what the engine adds; the Code tab does not list them.
            </p>
            {dynamicsError && (
              <div className="compile-error" role="alert">
                <strong>{dynamicsErrorTitle(dynamicsError)}</strong>
                <pre>{presentDynamicsError(dynamicsError, definition)}</pre>
              </div>
            )}
            <div className="dynamics-split">
              <label className="dynamics-block">
                Definition
                <textarea
                  aria-label="System dynamics definition"
                  spellCheck={false}
                  readOnly={dynamicsDefinitionReadOnly(running)}
                  value={definition}
                  onChange={(e) => {
                    if (!dynamicsDefinitionReadOnly(running)) setDefinition(e.target.value)
                  }}
                />
              </label>
              <label className="dynamics-block">
                Generated procedures
                <textarea
                  aria-label="Generated system dynamics procedures"
                  spellCheck={false}
                  readOnly={generatedProceduresReadOnly()}
                  value={dynamics?.source ?? ''}
                />
              </label>
            </div>
            <div className="code-actions">
              <button
                className="act"
                type="button"
                disabled={!dynamicsApplyEnabled(!!sessionId, running)}
                onClick={() => void applyDynamics()}
              >
                Apply
              </button>
              {running && <span className="err">{dynamicsLockedMessage}</span>}
            </div>
          </section>
        ) : shownTab === 'code' ? (
          <section className="code-panel">
            <MainTabs tab={shownTab} showDynamics={showDynamics} onChange={requestTab} />
            <textarea
              aria-label="Model code"
              spellCheck={false}
              value={code}
              onChange={(e) => setCode(e.target.value)}
            />
            <div className="code-actions">
              <button className="act" type="button" disabled={!sessionId} onClick={() => void applyCode()}>
                Apply code
              </button>
            </div>
          </section>
        ) : shownTab === 'widgets' ? (
          <section className="code-panel" aria-label="Widget YAML">
            <MainTabs tab={shownTab} showDynamics={showDynamics} onChange={requestTab} />
            <textarea
              aria-label="Widget YAML"
              spellCheck={false}
              value={widgetDraft}
              onChange={(e) => {
                const typed = noteDraftTyped(e.target.value)
                widgetDirty.current = typed.dirty
                setWidgetDraft(typed.text)
                setWidgetError(null)
              }}
            />
            <div className="code-actions">
              <button
                className="act"
                type="button"
                disabled={!widgetsApplyEnabled(!!sessionId, frame?.running ?? false)}
                onClick={() => void applyWidgets()}
              >
                Apply
              </button>
              {(frame?.running ?? false) && <span className="err">{widgetsLockedMessage}</span>}
            </div>
            {widgetError && <pre className="err">{widgetError}</pre>}
          </section>
        ) : shownTab === 'info' ? (
          <section className="info-panel" aria-label="Model info">
            <MainTabs tab={shownTab} showDynamics={showDynamics} onChange={requestTab} />
            <InfoView
              key={`${modelName}\0${modelDir ?? ''}`}
              markdown={info}
              modelDir={modelDir}
              loading={booting && info === ''}
            />
          </section>
        ) : shownTab === 'world' ? (
          <section className="world-panel" aria-label="World settings">
            <MainTabs tab={shownTab} showDynamics={showDynamics} onChange={requestTab} />
            <FrameCapControl
              fps={frame?.frameRateCap ?? 24}
              disabled={!sessionId}
              onChange={(fps) => {
                if (sessionId) void frameRateMut({ id: sessionId, fps })
              }}
            />
            <ViewUpdatesControl
              mode={viewUpdatesFromModel(frame?.world.viewUpdates ?? settingsQ.data?.worldSettings.viewUpdates)}
              disabled={!sessionId}
              onChange={(mode) => {
                if (sessionId) void viewUpdatesMut({ id: sessionId, mode })
              }}
            />
            <WorldSettingsForm
              world={frame?.world ?? settingsQ.data?.worldSettings ?? null}
              disabled={!sessionId || !(frame?.world || settingsQ.data?.worldSettings)}
              dt={showWorldDt(showDynamics) ? (definitionDt(definition) ?? '') : null}
              serverDt={dynamics?.dt ?? null}
              onDtChange={(value) => setDefinition((current) => replaceDefinitionDt(current, value))}
              onApply={onWorld}
              onPopulateSeed={onPopulateSeed}
              onSeedOverride={onSeedOverride}
              onFlushSeed={onFlushSeed}
              onDirtyChange={onWorldDirty}
              registerApply={registerWorldApply}
              registerFlushSeed={registerFlushSeed}
            />
          </section>
        ) : (
          <div
            className="interface-slot"
            ref={interfaceRef}
            onDragEnter={(e) => {
              if (!dragHasFiles(e)) return
              e.preventDefault()
              setDropping(true)
            }}
            onDragOver={(e) => {
              if (!dragHasFiles(e)) return
              e.preventDefault()
              e.dataTransfer.dropEffect = 'copy'
              setDropping(true)
            }}
            onDragLeave={(e) => {
              const next = e.relatedTarget
              if (next instanceof Node && e.currentTarget.contains(next)) return
              setDropping(false)
            }}
            onDrop={(e) => {
              e.preventDefault()
              setDropping(false)
              void onPickFile(e.dataTransfer.files?.[0])
            }}
          >
            {interfaceMode === 'netlogo' ? (
              <section className={dropping ? 'view drop' : 'view'} aria-label="Interface">
                <div className="view-bar">
                  <MainTabs tab={shownTab} showDynamics={showDynamics} onChange={requestTab} />
                  <LayoutToggle
                    choice={layoutChoice}
                    onChange={chooseLayout}
                    forcedColumn={frame != null && !positionsUsable}
                  />
                  <GridControl spacing={grid} onChange={chooseGrid} />
                  <button
                    type="button"
                    className="arrange"
                    disabled={!widgetsApplyEnabled(!!sessionId, running)}
                    title={running ? widgetsLockedMessage : 'Lay the view and widgets out on the grid'}
                    onClick={() => setArrangeAsk(true)}
                  >
                    Arrange
                  </button>
                  <div className="model-heading">
                    <h1 className="model-title" data-model-title={modelTitle} title={modelTitle}>
                      {modelTitle}
                    </h1>
                    {sessionChip && (
                      <span className="session-mark" title={sessionChip.title} aria-label={`Session ${sessionChip.title}`}>
                        {sessionChip.label}
                      </span>
                    )}
                  </div>
                </div>
                <InterfaceCanvas
                  view={viewBox}
                  dropping={dropping}
                  grid={grid}
                  world={<PopoutSlot pending={viewPending} />}
                  items={widgets.map((w) => ({
                    key: `${modelName}-${w.index}`,
                    box: { x: w.x, y: w.y, w: w.width, h: w.height },
                    node: (
                      <WidgetView
                        widget={w}
                        fitted
                        live={running && active === w.index}
                        outputText={outputText}
                        plot={plotFor(frame, w)}
                        series={plotSeries}
                        onPress={() => void onPress(w)}
                        onSlider={(value) => sessionId && void sliderMut({ id: sessionId, index: w.index, value })}
                        onSwitch={(on) => sessionId && void switchMut({ id: sessionId, index: w.index, on })}
                        onChooser={(current) => sessionId && void chooserMut({ id: sessionId, index: w.index, current })}
                        onInput={(text) => sessionId && void inputMut({ id: sessionId, index: w.index, text })}
                      />
                    ),
                  }))}
                />
                <div className="view-meta">{viewMeta}</div>
                {notes.map((note) => (
                  <p className="note" key={note}>{note}</p>
                ))}
              </section>
            ) : (
              <HSplit
                trailingSize={sidebarW}
                onTrailingSize={setSidebarW}
                minLeading={320}
                minTrailing={220}
                label="Resize widgets panel"
                leading={
                  <section className={dropping ? 'view drop' : 'view'}>
                    <div className="view-bar">
                      <MainTabs tab={shownTab} showDynamics={showDynamics} onChange={requestTab} />
                      <LayoutToggle
                        choice={layoutChoice}
                        onChange={chooseLayout}
                        forcedColumn={frame != null && !positionsUsable}
                      />
                      <GridControl spacing={grid} onChange={chooseGrid} />
                      <button
                        type="button"
                        className="arrange"
                        disabled={!widgetsApplyEnabled(!!sessionId, running)}
                        title={running ? widgetsLockedMessage : 'Lay the view and widgets out on the grid'}
                        onClick={() => setArrangeAsk(true)}
                      >
                        Arrange
                      </button>
                      <div className="model-heading">
                        <h1 className="model-title" data-model-title={modelTitle} title={modelTitle}>
                          {modelTitle}
                        </h1>
                        {sessionChip && (
                          <span className="session-mark" title={sessionChip.title} aria-label={`Session ${sessionChip.title}`}>
                            {sessionChip.label}
                          </span>
                        )}
                      </div>
                    </div>
                    <div className="canvas-wrap">
                      <PopoutSlot pending={viewPending} />
                      {dropping && <div className="drop-hint">Drop a .nlogo, .nlogox, .nlogo3d, or .nlogox3d file</div>}
                    </div>
                    <div className="view-meta">{viewMeta}</div>
                  </section>
                }
                trailing={
                  <aside className="side" aria-label="Interface widgets">
                    {widgets.length === 0 && (
                      <div className="empty">{booting ? 'Loading widgets…' : 'This model has no interface widgets.'}</div>
                    )}
                    {widgetNodes(false)}
                    {notes.map((note) => (
                      <p className="note" key={note}>{note}</p>
                    ))}
                  </aside>
                }
              />
            )}
          </div>
        )}
      </main>
        }
        trailing={
      <section className="command" aria-label="Command center">
        <pre ref={logRef}>{frame?.log.length ? frame.log.join('\n') : 'A reporter prints its result here.'}</pre>
        <form onSubmit={(e) => void onCommand(e)}>
          <input
            aria-label="Command"
            placeholder="show count turtles"
            title="Observer commands and reporters, one line at a time."
            value={command}
            onChange={(e) => setCommand(e.target.value)}
            disabled={!sessionId}
          />
          <button className="act" type="submit" disabled={!sessionId || !command.trim()}>
            Run
          </button>
        </form>
        {commandError && <div className="err">{commandError}</div>}
      </section>
        }
      />
      </div>
      {view !== 'app' && authStatus && (
        <AuthScreens
          view={view}
          onView={showPanel}
          onClose={hidePanel}
          onSignedIn={(user) => {
            setAuthStatus({ ...authStatus, user })
            const id = sessionIdRef.current
            if (id) void claimWorkspace(id).catch(() => {})
          }}
          claimCurrent={claimCurrentSession}
          onOpenWorkspace={openWorkspace}
          onNewSession={startFreshSession}
        />
      )}

      {library && (
        <LibraryBrowser
          listing={library}
          loading={libraryLoading}
          error={libraryError}
          selectedPath={readLastModelPath()}
          onOpen={(path) => void openLibraryPath(path)}
          onUp={(path) => void openLibraryPath(path)}
          onFile={(entry) => void openLibraryFile(entry)}
          onClose={() => {
            setLibrary(null)
            setLibraryError(null)
          }}
          onLocal={() => {
            setLibrary(null)
            setLibraryError(null)
            fileRef.current?.click()
          }}
        />
      )}
      {arrangeAsk && (
        <div className="modal-back" onMouseDown={() => setArrangeAsk(false)}>
          <div
            className="modal"
            role="dialog"
            aria-modal="true"
            aria-labelledby="arrange-title"
            onMouseDown={(e) => e.stopPropagation()}
            onKeyDown={(e) => {
              if (e.key === 'Escape') setArrangeAsk(false)
            }}
          >
            <p id="arrange-title">Rearrange the interface? This replaces the view and widget positions.</p>
            <div className="modal-actions">
              <button type="button" onClick={() => setArrangeAsk(false)}>Cancel</button>
              <button type="button" className="apply" autoFocus onClick={() => void confirmArrange()}>
                Arrange
              </button>
            </div>
          </div>
        </div>
      )}
      {leaveTo && (
        <div className="modal-back" onMouseDown={() => { if (!leaving) setLeaveTo(null) }}>
          <div
            className="modal"
            role="dialog"
            aria-modal="true"
            aria-labelledby="apply-changes-title"
            onMouseDown={(e) => e.stopPropagation()}
            onKeyDown={(e) => {
              if (e.key === 'Escape' && !leaving) setLeaveTo(null)
            }}
          >
            <p id="apply-changes-title">Apply changes?</p>
            <div className="modal-actions">
              <button type="button" disabled={leaving} onClick={() => setLeaveTo(null)}>Cancel</button>
              <button type="button" className="apply" autoFocus disabled={leaving} onClick={() => void applyAndLeave()}>
                Apply
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
    <BoundInspector />
    </PopoutRoot>
    </ViewInput>
  )
}

// interfaceModelTitle is the name NetLogo puts in the window title:
// the file name without its extension. A missing name, or a file
// named Untitled, is a blank model.
function worldGeometryKey(frame: Frame | null) {
  if (!frame) return ''
  const w = frame.world
  return [
    w.minPxcor,
    w.maxPxcor,
    w.minPycor,
    w.maxPycor,
    w.minPzcor ?? 0,
    w.maxPzcor ?? 0,
    w.patchSize,
    w.wrapX ? 1 : 0,
    w.wrapY ? 1 : 0,
    w.wrapZ ? 1 : 0,
  ].join(',')
}

function interfaceModelTitle(modelName: string): string {
  const base = modelName.replace(/\.nlogo(?:x3d|x|3d)?$/i, '').trim()
  if (base === '' || /^untitled$/i.test(base)) return 'Untitled'
  return base
}

function MainTabs({
  tab,
  showDynamics,
  onChange,
}: {
  tab: MainTab
  showDynamics: boolean
  onChange: (next: MainTab) => void
}) {
  return (
    <div className="tabs">
      {visibleMainTabs(showDynamics).map((id) => (
        <button type="button" key={id} className={tab === id ? 'on' : undefined} onClick={() => onChange(id)}>
          {mainTabLabel(id)}
        </button>
      ))}
    </div>
  )
}

function FrameCapControl({
  fps,
  disabled,
  onChange,
}: {
  fps: number
  disabled: boolean
  onChange: (fps: number) => void
}) {
  const [text, setText] = useState(String(fps || 24))
  const focused = useRef(false)
  useEffect(() => {
    if (!focused.current) setText(String(fps || 24))
  }, [fps])
  return (
    <label className="frame-cap">
      max fps
      <input
        type="number"
        min={1}
        max={120}
        step={1}
        aria-label="max fps"
        value={text}
        disabled={disabled}
        onFocus={() => {
          focused.current = true
        }}
        onBlur={() => {
          focused.current = false
          const n = Number(text)
          if (Number.isInteger(n) && n >= 1 && n <= 120) {
            onChange(n)
            setText(String(n))
          } else {
            setText(String(fps || 24))
          }
        }}
        onChange={(e) => {
          const next = e.target.value
          setText(next)
          const n = Number(next)
          if (next !== '' && Number.isInteger(n) && n >= 1 && n <= 120) onChange(n)
        }}
      />
    </label>
  )
}

function ViewUpdatesControl({
  mode,
  disabled,
  onChange,
}: {
  mode: ViewUpdates
  disabled: boolean
  onChange: (mode: ViewUpdates) => void
}) {
  return (
    <label className="frame-cap">
      view updates
      <select
        aria-label="view updates"
        value={mode}
        disabled={disabled}
        onChange={(e) => onChange(viewUpdatesFromModel(e.target.value))}
      >
        {viewUpdateChoices.map((choice) => (
          <option key={choice.value} value={choice.value}>
            {choice.label}
          </option>
        ))}
      </select>
    </label>
  )
}

function WorldSettingsForm({
  world,
  disabled,
  dt,
  serverDt,
  onDtChange,
  onApply,
  onPopulateSeed,
  onSeedOverride,
  onFlushSeed,
  onDirtyChange,
  registerApply,
  registerFlushSeed,
}: {
  world: WorldView | null
  disabled: boolean
  // dt is null when this model has no System Dynamics section.
  dt: string | null
  serverDt: string | null
  onDtChange: (value: string) => void
  onApply: (next: WorldView, dt: string | null) => Promise<string | null>
  onPopulateSeed: () => Promise<{ seed: string | null; message: string | null }>
  onSeedOverride: (on: boolean) => Promise<string | null>
  onFlushSeed: (seed: string) => Promise<string | null>
  onDirtyChange: (dirty: boolean) => void
  registerApply: (apply: (() => Promise<boolean>) | null) => void
  registerFlushSeed: (flush: (() => Promise<string | null>) | null) => void
}) {
  const [draft, setDraft] = useState<WorldDraft>({
    minPxcor: '0',
    maxPxcor: '99',
    minPycor: '0',
    maxPycor: '99',
    minPzcor: '0',
    maxPzcor: '0',
    patchSize: '12',
    wrapX: true,
    wrapY: true,
    wrapZ: false,
    rngSeed: '',
  })
  const [error, setError] = useState<string | null>(null)
  const [synced, setSynced] = useState(false)
  const showZ = world?.threeD === true
  const signature = world
    ? `${world.minPxcor},${world.maxPxcor},${world.minPycor},${world.maxPycor},${world.minPzcor ?? 0},${world.maxPzcor ?? 0},${world.patchSize},${world.wrapX},${world.wrapY},${world.wrapZ ?? false},${world.threeD ?? false}`
    : ''
  // Keep the seed box on the server value unless the user has edited it.
  // A geometry change still replaces the whole draft below.
  const serverSeed = world?.rngSeed ?? ''
  const [seenSeed, setSeenSeed] = useState(serverSeed)
  if (serverSeed !== seenSeed) {
    setSeenSeed(serverSeed)
    setDraft((d) => (d.rngSeed === seenSeed ? { ...d, rngSeed: serverSeed } : d))
  }
  const serverOverride = world?.seedOverride === true
  const [override, setOverride] = useState(serverOverride)
  const [seenOverride, setSeenOverride] = useState(serverOverride)
  if (serverOverride !== seenOverride) {
    setSeenOverride(serverOverride)
    setOverride(serverOverride)
  }
  const controls = seedControlState(override, disabled)

  useEffect(() => {
    if (!world) return
    setDraft({
      minPxcor: String(world.minPxcor),
      maxPxcor: String(world.maxPxcor),
      minPycor: String(world.minPycor),
      maxPycor: String(world.maxPycor),
      minPzcor: String(world.minPzcor ?? 0),
      maxPzcor: String(world.maxPzcor ?? 0),
      patchSize: String(world.patchSize),
      wrapX: world.wrapX,
      wrapY: world.wrapY,
      wrapZ: world.wrapZ ?? false,
      rngSeed: world.rngSeed ?? '',
    })
    setError(null)
    setSynced(true)
  }, [signature]) // eslint-disable-line react-hooks/exhaustive-deps

  const dtDirty = dt != null && serverDt != null && dt.trim() !== serverDt.trim()
  const dirty = (synced && world != null && worldDraftDirty(draft, world, override)) || dtDirty
  useEffect(() => {
    onDirtyChange(dirty)
  }, [dirty, onDirtyChange])
  useEffect(() => () => onDirtyChange(false), [onDirtyChange])

  async function submitDraft() {
    const parsed = parseWorldDraft(draft, showZ, override)
    if (typeof parsed === 'string') {
      setError(parsed)
      return false
    }
    // Override on always sends the seed, even when it matches the server,
    // so a second Apply cannot skip the reseed. Override off omits it.
    const next: WorldView = {
      ...parsed,
      rngSeed: rngSeedForApply(override, draft.rngSeed),
      seedOverride: override,
    }
    if (dt != null && dt.trim() !== (serverDt ?? '').trim()) {
      const invalid = worldDtError(dt)
      if (invalid) {
        setError(invalid)
        return false
      }
    }
    setError(null)
    const message = await onApply(next, dt)
    setError(message)
    return message == null
  }

  async function toggleOverride(on: boolean) {
    setOverride(on)
    const message = await onSeedOverride(on)
    if (message) setError(message)
  }

  async function populate() {
    const result = await onPopulateSeed()
    if (result.message) {
      setError(result.message)
      return
    }
    if (result.seed) setDraft((d) => ({ ...d, rngSeed: result.seed ?? '' }))
    setError(null)
  }

  useEffect(() => {
    registerApply(submitDraft)
    return () => registerApply(null)
  }, [registerApply, draft, showZ, onApply, override, dt, serverDt]) // eslint-disable-line react-hooks/exhaustive-deps

  useEffect(() => {
    registerFlushSeed(async () => {
      if (!override || !world) return null
      const err = rngSeedError(draft.rngSeed)
      if (err) return err
      if (draft.rngSeed === (world.rngSeed ?? '') && world.seedOverride === true) return null
      return onFlushSeed(draft.rngSeed)
    })
    return () => registerFlushSeed(null)
  }, [registerFlushSeed, override, world, draft.rngSeed, onFlushSeed])

  async function apply(event: FormEvent) {
    event.preventDefault()
    await submitDraft()
  }

  return (
    <form className="world-settings" onSubmit={(e) => void apply(e)}>
      <div className="seed">
        <label className="check">
          <input
            type="checkbox"
            aria-label="Seed override"
            checked={override}
            disabled={controls.overrideDisabled}
            onChange={(e) => void toggleOverride(e.target.checked)}
          />
          Seed override
        </label>
        <span>RNG Seed</span>
        <input
          aria-label="RNG Seed"
          size={12}
          inputMode="numeric"
          spellCheck={false}
          autoCapitalize="off"
          autoCorrect="off"
          autoComplete="off"
          value={draft.rngSeed}
          disabled={controls.seedDisabled}
          onChange={(e) => setDraft({ ...draft, rngSeed: e.target.value })}
        />
        <button className="iface" type="button" aria-label="Random RNG seed" disabled={controls.randomDisabled} onClick={() => void populate()}>
          Random
        </button>
      </div>
      <p className="hint">
        Check Seed override, enter a seed, then press setup and go. Press setup again to repeat the run.
        A random-seed command in the model still runs during that setup.
      </p>
      {dt != null && (
        <div className="dt-field">
          <label className="patch">
            dt
            <input
              aria-label="system dynamics dt"
              size={8}
              inputMode="decimal"
              spellCheck={false}
              value={dt}
              disabled={disabled}
              onChange={(e) => onDtChange(e.target.value)}
            />
          </label>
          <p className="hint">{worldDtHelp}</p>
        </div>
      )}
      <div className="axes">
        <span />
        <span className="col">min</span>
        <span className="col">max</span>
        <span className="axis">pxcor</span>
        <input aria-label="min pxcor" size={4} inputMode="numeric" value={draft.minPxcor} disabled={disabled} onChange={(e) => setDraft({ ...draft, minPxcor: e.target.value })} />
        <input aria-label="max pxcor" size={4} inputMode="numeric" value={draft.maxPxcor} disabled={disabled} onChange={(e) => setDraft({ ...draft, maxPxcor: e.target.value })} />
        <span className="axis">pycor</span>
        <input aria-label="min pycor" size={4} inputMode="numeric" value={draft.minPycor} disabled={disabled} onChange={(e) => setDraft({ ...draft, minPycor: e.target.value })} />
        <input aria-label="max pycor" size={4} inputMode="numeric" value={draft.maxPycor} disabled={disabled} onChange={(e) => setDraft({ ...draft, maxPycor: e.target.value })} />
        {showZ && (
          <>
            <span className="axis">pzcor</span>
            <input aria-label="min pzcor" size={4} inputMode="numeric" value={draft.minPzcor} disabled={disabled} onChange={(e) => setDraft({ ...draft, minPzcor: e.target.value })} />
            <input aria-label="max pzcor" size={4} inputMode="numeric" value={draft.maxPzcor} disabled={disabled} onChange={(e) => setDraft({ ...draft, maxPzcor: e.target.value })} />
          </>
        )}
      </div>
      <div className="extras">
        <label className="patch">
          patch
          <input aria-label="patch size" size={4} inputMode="decimal" value={draft.patchSize} disabled={disabled} onChange={(e) => setDraft({ ...draft, patchSize: e.target.value })} />
        </label>
        <label className="check">
          <input type="checkbox" aria-label="wrap x" checked={draft.wrapX} disabled={disabled} onChange={(e) => setDraft({ ...draft, wrapX: e.target.checked })} />
          wrap x
        </label>
        <label className="check">
          <input type="checkbox" aria-label="wrap y" checked={draft.wrapY} disabled={disabled} onChange={(e) => setDraft({ ...draft, wrapY: e.target.checked })} />
          wrap y
        </label>
        {showZ && (
          <label className="check">
            <input type="checkbox" aria-label="wrap z" checked={draft.wrapZ} disabled={disabled} onChange={(e) => setDraft({ ...draft, wrapZ: e.target.checked })} />
            wrap z
          </label>
        )}
      </div>
      <button className="iface" type="submit" disabled={disabled}>Apply</button>
      {error && <p className="err">{error}</p>}
    </form>
  )
}

type WorldDraft = {
  minPxcor: string
  maxPxcor: string
  minPycor: string
  maxPycor: string
  minPzcor: string
  maxPzcor: string
  patchSize: string
  wrapX: boolean
  wrapY: boolean
  wrapZ: boolean
  rngSeed: string
}

function worldDraftDirty(draft: WorldDraft, world: WorldView, seedOverride: boolean) {
  const xy =
    !sameNumber(draft.minPxcor, world.minPxcor) ||
    !sameNumber(draft.maxPxcor, world.maxPxcor) ||
    !sameNumber(draft.minPycor, world.minPycor) ||
    !sameNumber(draft.maxPycor, world.maxPycor) ||
    !sameNumber(draft.patchSize, world.patchSize) ||
    draft.wrapX !== world.wrapX ||
    draft.wrapY !== world.wrapY ||
    (seedOverride && draft.rngSeed !== (world.rngSeed ?? ''))
  if (world.threeD !== true) return xy
  return (
    xy ||
    !sameNumber(draft.minPzcor, world.minPzcor ?? 0) ||
    !sameNumber(draft.maxPzcor, world.maxPzcor ?? 0) ||
    draft.wrapZ !== (world.wrapZ ?? false)
  )
}

function sameNumber(raw: string, live: number) {
  const text = raw.trim()
  if (text === '') return false
  const n = Number(text)
  return Number.isFinite(n) && n === live
}

function parseWorldDraft(draft: WorldDraft, threeD: boolean, seedOverride: boolean): WorldView | string {
  if (seedOverride) {
    const seedError = rngSeedError(draft.rngSeed)
    if (seedError) return seedError
  }
  const minPxcor = Number(draft.minPxcor)
  const maxPxcor = Number(draft.maxPxcor)
  const minPycor = Number(draft.minPycor)
  const maxPycor = Number(draft.maxPycor)
  const patchSize = Number(draft.patchSize)
  const coords = [minPxcor, maxPxcor, minPycor, maxPycor]
  let minPzcor = 0
  let maxPzcor = 0
  if (threeD) {
    minPzcor = Number(draft.minPzcor)
    maxPzcor = Number(draft.maxPzcor)
    coords.push(minPzcor, maxPzcor)
  }
  if (!coords.every((n) => Number.isInteger(n))) {
    return 'Coordinates must be integers.'
  }
  const missesOrigin =
    minPxcor > 0 || maxPxcor < 0 || minPycor > 0 || maxPycor < 0 || (threeD && (minPzcor > 0 || maxPzcor < 0))
  if (missesOrigin) {
    return threeD ? 'The world must contain the origin (0, 0, 0).' : 'The world must contain the origin (0, 0).'
  }
  if (!(patchSize > 0) || patchSize > 100) {
    return 'Patch size must be greater than 0 and at most 100.'
  }
  const next: WorldView = {
    minPxcor,
    maxPxcor,
    minPycor,
    maxPycor,
    patchSize,
    wrapX: draft.wrapX,
    wrapY: draft.wrapY,
    rngSeed: draft.rngSeed,
  }
  if (!threeD) return next
  return { ...next, minPzcor, maxPzcor, wrapZ: draft.wrapZ, threeD: true }
}

type WorldApply = { message: string | null; procedures: string[] }

function worldGeometry(live: WorldView): WorldView {
  return {
    minPxcor: live.minPxcor,
    maxPxcor: live.maxPxcor,
    minPycor: live.minPycor,
    maxPycor: live.maxPycor,
    patchSize: live.patchSize,
    wrapX: live.wrapX,
    wrapY: live.wrapY,
    minPzcor: live.minPzcor,
    maxPzcor: live.maxPzcor,
    wrapZ: live.wrapZ,
    threeD: live.threeD,
  }
}

async function sendWorld(
  sessionId: string,
  next: WorldView,
  setWorldMut: (
    vars: Omit<WorldView, 'minPzcor' | 'maxPzcor' | 'wrapZ' | 'rngSeed' | 'seedOverride'> & {
      id: string
      minPzcor: number | null
      maxPzcor: number | null
      wrapZ: boolean | null
      rngSeed: string | null
      seedOverride: boolean | null
    },
  ) => Promise<{
    error?: { message: string }
    data?: { setWorld: { procedures?: string[] } }
  }>,
): Promise<WorldApply> {
  const res = await setWorldMut({
    id: sessionId,
    ...next,
    minPzcor: next.threeD ? (next.minPzcor ?? 0) : null,
    maxPzcor: next.threeD ? (next.maxPzcor ?? 0) : null,
    wrapZ: next.threeD ? (next.wrapZ ?? false) : null,
    rngSeed: next.rngSeed ?? null,
    seedOverride: next.seedOverride ?? null,
  })
  const message = (res.error?.message ?? '').replace(/^\[GraphQL\]\s*/i, '').trim()
  if (reportDisconnect(message)) return { message: 'Server disconnected. Reconnecting…', procedures: [] }
  if (message) return { message, procedures: [] }
  return { message: null, procedures: res.data?.setWorld.procedures ?? [] }
}

function dragHasFiles(event: DragEvent) {
  return Array.from(event.dataTransfer?.types ?? []).includes('Files')
}

function presentCompileError(message: string, source: string, filename?: string) {
  const cleaned = message.replace(/^\[GraphQL\]\s*/i, '').trim()
  const match = /line (\d+)/i.exec(cleaned)
  if (!match) return cleaned
  const n = Number(match[1])
  const lines = filename ? codeLines(filename, source) : source.replace(/\r\n/g, '\n').replace(/\r/g, '\n').split('\n')
  const text = lines[n - 1]
  if (text == null) return cleaned
  return `${cleaned}\n${String(n).padStart(4, ' ')} | ${text}`
}

function codeLines(filename: string, source: string) {
  let code = source.replace(/\r\n/g, '\n').replace(/\r/g, '\n')
  const lower = filename.toLowerCase()
  const xml = lower.endsWith('.nlogox') || lower.endsWith('.nlogox3d') || /^\s*<\?xml/.test(code) || /^\s*<model[\s>]/.test(code)
  if (xml) {
    const found = code.match(/<code[^>]*>([\s\S]*?)<\/code>/i)
    if (found) {
      code = found[1].replace(/^\s*<!\[CDATA\[/, '').replace(/\]\]>\s*$/, '')
    }
  } else {
    const sep = code.indexOf('@#$#@#$#@')
    if (sep >= 0) code = code.slice(0, sep)
  }
  return code.split('\n')
}

function foreverIndex(widgets: { index: number; kind: string; display: string; forever: boolean }[]) {
  const go = widgets.find((w) => w.kind === 'button' && w.forever && w.display.toLowerCase() === 'go')
  return go?.index ?? widgets.find((w) => w.kind === 'button' && w.forever)?.index ?? null
}

type OutputCursor = { epoch: number; seq: number; lines: string[]; partial: string }

function absorbOutput(state: OutputCursor, frame: Frame, setText: (text: string) => void) {
  let lines = state.lines
  if (frame.outputReset || frame.outputEpoch !== state.epoch || frame.outputSeq < state.seq) {
    lines = frame.outputAppend ?? []
  } else if (frame.outputSeq !== state.seq) {
    const append = frame.outputAppend ?? []
    const delta = frame.outputSeq - state.seq
    const extra = append.length - delta
    lines = state.lines.concat(extra > 0 ? append.slice(extra) : append)
  }
  if (lines.length > 2000) lines = lines.slice(-2000)
  const partial = frame.outputPartial ?? ''
  const same =
    lines === state.lines &&
    frame.outputEpoch === state.epoch &&
    frame.outputSeq === state.seq &&
    partial === state.partial
  state.epoch = frame.outputEpoch
  state.seq = frame.outputSeq
  state.lines = lines
  state.partial = partial
  if (same) return
  setText(joinOutput(lines, partial))
}

function joinOutput(lines: string[], partial: string) {
  if (!partial) return lines.join('\n')
  if (lines.length === 0) return partial
  return lines.join('\n') + '\n' + partial
}

function plotFor(frame: Frame | null, widget: Widget): PlotView | null {
  if (!frame || widget.kind !== 'plot') return null
  const name = widget.display.toLowerCase()
  return (frame.plots ?? []).find((plot) => plot.name.toLowerCase() === name) ?? null
}

function WidgetView({
  widget,
  fitted,
  live,
  outputText,
  plot,
  series,
  onPress,
  onSlider,
  onSwitch,
  onChooser,
  onInput,
}: {
  widget: Widget
  fitted?: boolean
  live: boolean
  outputText: string
  plot: PlotView | null
  series: PlotSeries
  onPress: () => void
  onSlider: (value: number) => void
  onSwitch: (on: boolean) => void
  onChooser: (current: number) => void
  onInput: (text: string) => void
}) {
  const [slider, setSlider] = useState<number | null>(null)
  const [text, setText] = useState<string | null>(null)
  const tip = widget.description ? { title: widget.description } : {}

  if (widget.kind === 'button') {
    const label = live ? 'stop' : widget.display
    return (
      <div className={fitted ? `widget ${widget.kind}` : 'widget'} {...tip}>
        <button
          type="button"
          className={live ? 'iface live' : widget.forever ? 'iface forever' : 'iface'}
          disabled={widget.disabled && !live}
          onClick={onPress}
        >
          {label}
          {widget.forever && !live ? ' ∞' : ''}
        </button>
      </div>
    )
  }

  if (widget.kind === 'slider') {
    const value = slider ?? widget.value ?? widget.min ?? 0
    const units = widget.units ? ` ${widget.units}` : ''
    return (
      <div className={fitted ? `widget ${widget.kind}` : 'widget'} {...tip}>
        <div className="label">{widget.display}</div>
        <input
          type="range"
          min={widget.min ?? 0}
          max={widget.max ?? 100}
          step={widget.step || 1}
          aria-label={widget.display}
          value={value}
          onChange={(e) => {
            const next = Number(e.target.value)
            setSlider(next)
            onSlider(next)
          }}
        />
        <div className="slider-val">{value}{units}</div>
      </div>
    )
  }

  if (widget.kind === 'switch') {
    return (
      <label className={fitted ? `switch ${widget.kind}` : 'switch'} {...tip}>
        <input
          type="checkbox"
          checked={widget.on ?? false}
          aria-label={widget.display}
          onChange={(e) => onSwitch(e.target.checked)}
        />
        {widget.display}
      </label>
    )
  }

  if (widget.kind === 'monitor') {
    const lines = monitorLines(widget.reading ?? '—')
    return (
      <div className={fitted ? `widget ${widget.kind}` : 'widget'} {...tip}>
        <div className="label">{widget.display}</div>
        <div className={lines.length > 1 ? 'readout readout-lines' : 'readout'}>
          {lines.map((line, i) => {
            const swatch = monitorSwatch(line)
            return (
              <div className="readout-line" key={i}>
                {swatch ? <span className="swatch" style={{ background: swatch }} aria-hidden="true" /> : null}
                <span>{line}</span>
              </div>
            )
          })}
        </div>
      </div>
    )
  }

  if (widget.kind === 'chooser') {
    return (
      <div className={fitted ? `widget ${widget.kind}` : 'widget'} {...tip}>
        <div className="label">{widget.display}</div>
        <select
          aria-label={widget.display}
          value={widget.current ?? 0}
          onChange={(e) => onChooser(Number(e.target.value))}
        >
          {(widget.choices ?? []).map((choice, i) => (
            <option key={i} value={i}>{choice}</option>
          ))}
        </select>
      </div>
    )
  }

  if (widget.kind === 'input') {
    const shown = text ?? widget.text ?? ''
    return (
      <div className={fitted ? `widget ${widget.kind}` : 'widget'} {...tip}>
        <div className="label">{widget.display}</div>
        <input
          type="text"
          aria-label={widget.display}
          value={shown}
          onChange={(e) => {
            setText(e.target.value)
            onInput(e.target.value)
          }}
        />
      </div>
    )
  }

  if (widget.kind === 'output') {
    return <OutputPanel widget={widget} text={outputText} fitted={fitted} />
  }

  if (widget.kind === 'note') {
    const font = widget.fontSize > 0 ? widget.fontSize : 12
    return (
      <p className="note" style={fitted ? { ['--note-font' as string]: font } : undefined} {...tip}>
        {widget.display}
      </p>
    )
  }

  if (widget.kind === 'plot') {
    if (!plot) {
      return (
        <div className="plot-card">
          <div className="label">{widget.display}</div>
        </div>
      )
    }
    return <PlotCard plot={plot} series={series} hint={widget.description} />
  }

  return null
}

function OutputPanel({ widget, text, fitted }: { widget: Widget; text: string; fitted?: boolean }) {
  const ref = useRef<HTMLPreElement>(null)
  useEffect(() => {
    const el = ref.current
    if (el) el.scrollTop = el.scrollHeight
  }, [text])
  const fontSize = widget.fontSize > 0 ? Math.min(28, Math.max(10, widget.fontSize)) : 12
  const height = widget.height > 0 ? Math.min(200, Math.max(72, widget.height)) : 120
  const style = fitted ? { fontSize: `${fontSize / 12}em` } : { fontSize, maxHeight: height }
  return (
    <div className="output-panel" aria-label="Output" title={widget.description || undefined}>
      <div className="label">Output</div>
      <pre ref={ref} style={style}>
        {text}
      </pre>
    </div>
  )
}

function FrameBridge({
  sessionId,
  onFrame,
  onError,
}: {
  sessionId: string
  onFrame: (frame: Frame) => void
  onError: (message: string) => void
}) {
  const [res] = useSubscription<{ frames: Frame }>({
    query: Frames,
    variables: { id: sessionId },
  })
  useEffect(() => {
    return () => silenceSounds()
  }, [sessionId])
  useEffect(() => {
    if (res.error) silenceSounds()
  }, [res.error])
  useEffect(() => {
    if (res.data?.frames) onFrame(res.data.frames)
  }, [res.data, onFrame])
  useEffect(() => {
    if (res.error) onError(res.error.message)
  }, [res.error, onError])
  return null
}
