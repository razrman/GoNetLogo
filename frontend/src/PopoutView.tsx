import { Suspense, createContext, lazy, useContext, useEffect, useRef, useState } from 'react'
import type { ReactNode } from 'react'
import { createPortal } from 'react-dom'
import { inspectorPopoutCss } from './inspectorLayout'
import {
  clampPopoutRect,
  defaultPopoutRect,
  dragPopout,
  letterbox,
  popupFeatures,
  preferFloatingPopout,
  readPopoutRect,
  resizePopout,
  worldAspect,
  writePopoutRect,
  type PopoutRect,
} from './popoutGeometry'
import type { World } from './types'
import { WorldCanvas } from './WorldCanvas'

const WorldView3D = lazy(() => import('./WorldView3D'))

type PopMode = 'docked' | 'window' | 'panel'

type PopoutContextValue = {
  mode: PopMode
  world: World | null
  pop: () => void
  dock: () => void
  // Where inspector popups are drawn. Null keeps them on the main page.
  // A popped-out window supplies an element in that document.
  inspectorRoot: HTMLElement | null
}

const PopoutContext = createContext<PopoutContextValue | null>(null)

export function usePopoutFrame(): PopoutContextValue | null {
  return useContext(PopoutContext)
}

const popoutStyleText = `
  html, body { margin: 0; height: 100%; background: #0c0e0a; overflow: hidden; }
  .popout-stage, .popout-fit { position: absolute; inset: 0; }
  .popout-letter { position: absolute; overflow: hidden; }
  .world3d { position: relative; width: 100%; height: 100%; overflow: hidden; }
  .world3d-canvas, canvas.world { width: 100%; height: 100%; display: block; touch-action: none; }
  .world3d-overlay {
    position: absolute; z-index: 2; top: 8px; left: 8px; display: flex; align-items: center;
    gap: 8px; padding: 4px 8px; border-radius: 8px; background: rgba(0, 0, 0, 0.55);
    color: #e8e8e0; font: 13px ui-sans-serif, system-ui, sans-serif;
  }
  .world3d-overlay button, .view-pop {
    font: inherit; padding: 2px 8px; border-radius: 6px; border: 1px solid #5a5f4f;
    background: #23261e; color: inherit; cursor: pointer;
  }
  .view-pop { position: absolute; z-index: 5; top: 8px; right: 8px; }
  ${inspectorPopoutCss}
`

function preparePopoutDocument(doc: Document): { view: HTMLElement; inspectors: HTMLElement } {
  doc.title = 'GoNetLogo view'
  if (!doc.getElementById('gonetlogo-popout-style')) {
    const style = doc.createElement('style')
    style.id = 'gonetlogo-popout-style'
    style.textContent = popoutStyleText
    doc.head.appendChild(style)
  }
  doc.body.replaceChildren()
  const mount = doc.createElement('div')
  mount.id = 'gonetlogo-popout'
  const inspectors = doc.createElement('div')
  inspectors.id = 'gonetlogo-inspectors'
  doc.body.append(mount, inspectors)
  return { view: mount, inspectors }
}

// three.js loads with the first 3D world. A 2D model never fetches it.
function LiveView({ world }: { world: World | null }) {
  if (world && (world.depth ?? 1) > 1) {
    return (
      <Suspense fallback={<WorldCanvas world={world} />}>
        <WorldView3D world={world} />
      </Suspense>
    )
  }
  return <WorldCanvas world={world} />
}

function Letterbox({ aspect, children }: { aspect: number; children: ReactNode }) {
  const ref = useRef<HTMLDivElement>(null)
  const [box, setBox] = useState({ x: 0, y: 0, width: 0, height: 0 })
  useEffect(() => {
    const el = ref.current
    if (!el) return
    const measure = () => {
      const next = letterbox(el.clientWidth, el.clientHeight, aspect)
      setBox((prev) => (prev.x === next.x && prev.y === next.y && prev.width === next.width && prev.height === next.height ? prev : next))
    }
    measure()
    const observer = new ResizeObserver(measure)
    observer.observe(el)
    return () => observer.disconnect()
  }, [aspect])
  return (
    <div className="popout-fit" ref={ref}>
      <div className="popout-letter" style={{ left: box.x, top: box.y, width: box.width, height: box.height }}>
        {children}
      </div>
    </div>
  )
}

function PoppedFrame({ aspect, onReturn, children }: { aspect: number; onReturn: () => void; children: ReactNode }) {
  return (
    <div className="popout-stage">
      <button type="button" className="view-pop" onClick={onReturn}>Return</button>
      <Letterbox aspect={aspect}>{children}</Letterbox>
    </div>
  )
}

export function PopoutRoot({ world, children }: { world: World | null; children: ReactNode }) {
  const [mode, setMode] = useState<PopMode>('docked')
  const [host, setHost] = useState<HTMLElement | null>(null)
  const [inspectorRoot, setInspectorRoot] = useState<HTMLElement | null>(null)
  const [rect, setRect] = useState<PopoutRect>(() => readPopoutRect() ?? defaultPopoutRect(960, 720))
  const winRef = useRef<Window | null>(null)
  const docking = useRef(false)
  const aspect = worldAspect(world?.width ?? 0, world?.height ?? 0)

  function attachPanelInspectors(node: HTMLElement | null) {
    setInspectorRoot((current) => {
      if (node) return node
      // The floating panel unmounts when a real window opens. Keep that
      // window's inspector layer.
      if (current && current.ownerDocument !== document) return current
      return null
    })
  }

  function remember(next: PopoutRect) {
    setRect(next)
    writePopoutRect(next)
  }

  function dock() {
    if (docking.current) return
    docking.current = true
    const win = winRef.current
    winRef.current = null
    if (win && !win.closed) {
      remember({ x: win.screenX, y: win.screenY, width: win.innerWidth, height: win.innerHeight })
      win.close()
    }
    setHost(null)
    setInspectorRoot(null)
    setMode('docked')
    docking.current = false
  }

  function pop() {
    const viewportW = window.innerWidth
    const viewportH = window.innerHeight
    const coarse = window.matchMedia('(pointer: coarse)').matches
    const next = clampPopoutRect(readPopoutRect() ?? defaultPopoutRect(viewportW, viewportH), viewportW, viewportH)
    remember(next)
    if (preferFloatingPopout(viewportW, coarse)) {
      setMode('panel')
      return
    }
    const win = window.open('', 'gonetlogo-view', popupFeatures(next))
    if (!win || win.closed) {
      setMode('panel')
      return
    }
    const prepared = preparePopoutDocument(win.document)
    winRef.current = win
    setHost(prepared.view)
    setInspectorRoot(prepared.inspectors)
    setMode('window')
  }

  useEffect(() => {
    const win = winRef.current
    if (mode !== 'window' || !win) return
    let raf = 0
    let last = ''
    let savedAt = 0
    const tick = () => {
      if (win.closed) {
        dock()
        return
      }
      const next = { x: win.screenX, y: win.screenY, width: win.innerWidth, height: win.innerHeight }
      const key = `${next.x},${next.y},${next.width},${next.height}`
      const now = Date.now()
      if (key !== last && now - savedAt > 200) {
        last = key
        savedAt = now
        writePopoutRect(next)
      }
      raf = win.requestAnimationFrame(tick)
    }
    raf = win.requestAnimationFrame(tick)
    const onHide = () => dock()
    win.addEventListener('pagehide', onHide)
    return () => {
      try {
        win.cancelAnimationFrame(raf)
        win.removeEventListener('pagehide', onHide)
      } catch {
        // The window is already gone.
      }
    }
    // dock closes over the latest writers. Re-binding on world changes
    // would restart the frame loop for every tick.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [mode])

  const live = <LiveView world={world} />
  const popped = mode === 'window' && host
    ? createPortal(<PoppedFrame aspect={aspect} onReturn={dock}>{live}</PoppedFrame>, host)
    : mode === 'panel'
      ? createPortal(
          <FloatingPanel rect={rect} aspect={aspect} onReturn={dock} onRect={remember} onInspectorRoot={attachPanelInspectors}>
            {live}
          </FloatingPanel>,
          document.body,
        )
      : null

  return (
    <PopoutContext.Provider value={{ mode, world, pop, dock, inspectorRoot }}>
      {children}
      {popped}
    </PopoutContext.Provider>
  )
}

function FloatingPanel({
  rect,
  aspect,
  onReturn,
  onRect,
  onInspectorRoot,
  children,
}: {
  rect: PopoutRect
  aspect: number
  onReturn: () => void
  onRect: (next: PopoutRect) => void
  onInspectorRoot: (node: HTMLElement | null) => void
  children: ReactNode
}) {
  function track(start: PointerEvent, apply: (dx: number, dy: number) => PopoutRect) {
    const x0 = start.clientX
    const y0 = start.clientY
    const move = (ev: PointerEvent) => {
      onRect(apply(ev.clientX - x0, ev.clientY - y0))
    }
    const up = (ev: PointerEvent) => {
      onRect(apply(ev.clientX - x0, ev.clientY - y0))
      window.removeEventListener('pointermove', move)
      window.removeEventListener('pointerup', up)
    }
    window.addEventListener('pointermove', move)
    window.addEventListener('pointerup', up)
  }
  return (
    <div className="view-popout-panel" style={{ left: rect.x, top: rect.y, width: rect.width, height: rect.height }}>
      <div
        className="view-popout-bar"
        onPointerDown={(event) => {
          if (event.target instanceof Element && event.target.closest('button')) return
          const base = rect
          track(event.nativeEvent, (dx, dy) => dragPopout(base, dx, dy, window.innerWidth, window.innerHeight))
        }}
      >
        <span>View</span>
        <button type="button" onClick={onReturn}>Return</button>
      </div>
      <div className="view-popout-body">
        <Letterbox aspect={aspect}>{children}</Letterbox>
      </div>
      <div className="popout-inspector-root" ref={onInspectorRoot} />
      <button
        type="button"
        className="view-popout-resize"
        aria-label="Resize view"
        onPointerDown={(event) => {
          event.stopPropagation()
          const base = rect
          track(event.nativeEvent, (dx, dy) => resizePopout(base, dx, dy, window.innerWidth, window.innerHeight))
        }}
      />
    </div>
  )
}

export function PopoutSlot({ pending }: { pending?: ReactNode }) {
  const ctx = useContext(PopoutContext)
  if (!ctx) return pending ?? null
  if (ctx.mode !== 'docked') {
    return (
      <div className="view-popout-placeholder">
        <p>The view is popped out.</p>
        <button type="button" onClick={ctx.dock}>Return</button>
      </div>
    )
  }
  return (
    <div className="popout-dock">
      {ctx.world && (
        <button type="button" className="view-pop" onClick={ctx.pop}>
          Pop out
        </button>
      )}
      {pending ?? <LiveView world={ctx.world} />}
    </div>
  )
}
