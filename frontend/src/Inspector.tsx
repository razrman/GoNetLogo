import { createContext, useContext, useEffect, useMemo, useRef, useState, type PointerEvent as ReactPointerEvent, type ReactNode } from 'react'
import { createPortal } from 'react-dom'
import { client } from './api'
import { clampInspectorOffset, groupInspectorVariables, inspectorMaxHeight, inspectorTitle, inspectorViewWindow, inspectorViewport, topInspection, type InspectorOffset } from './inspectorLayout'
import { usePopoutFrame } from './PopoutView'
import type { InspectTarget, MouseSample } from './mouse'
import { mouseMoveIntervalMs, shouldSendMouse } from './mouse'
import type { Inspection } from './types'

const SetMouse = `
  mutation SetMouse($id: ID!, $down: Boolean!, $inside: Boolean!, $x: Float!, $y: Float!) {
    setMouse(sessionId: $id, down: $down, inside: $inside, x: $x, y: $y)
  }
`

const InspectAgent = `
  mutation InspectAgent($id: ID!, $kind: String!, $who: Int, $pxcor: Int, $pycor: Int, $pzcor: Int) {
    inspectAgent(sessionId: $id, kind: $kind, who: $who, pxcor: $pxcor, pycor: $pycor, pzcor: $pzcor)
  }
`

const StopInspectingAgent = `
  mutation StopInspectingAgent($id: ID!, $kind: String!, $who: Int, $pxcor: Int, $pycor: Int, $pzcor: Int) {
    stopInspectingAgent(sessionId: $id, kind: $kind, who: $who, pxcor: $pxcor, pycor: $pycor, pzcor: $pzcor)
  }
`

type ViewInputApi = {
  mouse: (sample: MouseSample) => void
  inspect: (target: InspectTarget) => void
}

const ViewInputContext = createContext<ViewInputApi | null>(null)

const InspectFrameContext = createContext<{ items: Inspection[]; onClose: (item: Inspection) => void } | null>(null)

export function useViewInput(): ViewInputApi | null {
  return useContext(ViewInputContext)
}

function targetVars(target: InspectTarget) {
  return {
    kind: target.kind,
    who: target.who ?? null,
    pxcor: target.pxcor ?? null,
    pycor: target.pycor ?? null,
    pzcor: target.pzcor ?? null,
  }
}

// ViewInput sends the pointer and inspect clicks for every view, including
// the popped-out one. Moves are throttled. Downs and ups are not.
export function ViewInput({
  sessionId,
  inspections,
  children,
}: {
  sessionId: string | null
  inspections: Inspection[]
  children: ReactNode
}) {
  const sessionRef = useRef(sessionId)
  useEffect(() => {
    sessionRef.current = sessionId
  }, [sessionId])
  const lastMove = useRef(0)
  const pending = useRef<MouseSample | null>(null)
  const timer = useRef(0)

  const api = useMemo<ViewInputApi>(() => {
    const send = (sample: MouseSample) => {
      const id = sessionRef.current
      if (!id) return
      void client.mutation(SetMouse, {
        id,
        down: sample.down,
        inside: sample.inside,
        x: sample.x,
        y: sample.y,
      }).toPromise()
    }
    const flushLater = () => {
      if (timer.current) return
      const wait = Math.max(0, mouseMoveIntervalMs - (performance.now() - lastMove.current))
      timer.current = window.setTimeout(() => {
        timer.current = 0
        const next = pending.current
        pending.current = null
        if (!next) return
        lastMove.current = performance.now()
        send(next)
      }, wait)
    }
    return {
      mouse(sample) {
        if (sample.kind !== 'move') {
          pending.current = null
          lastMove.current = performance.now()
          send(sample)
          return
        }
        const now = performance.now()
        if (shouldSendMouse('move', now, lastMove.current)) {
          pending.current = null
          lastMove.current = now
          send(sample)
          return
        }
        pending.current = sample
        flushLater()
      },
      inspect(target) {
        const id = sessionRef.current
        if (!id) return
        void client.mutation(InspectAgent, { id, ...targetVars(target) }).toPromise()
      },
    }
  }, [])

  const close = (item: Inspection) => {
    if (!sessionId) return
    void client.mutation(StopInspectingAgent, {
      id: sessionId,
      kind: item.kind,
      who: item.who ?? null,
      pxcor: item.pxcor ?? null,
      pycor: item.pycor ?? null,
      pzcor: item.pzcor ?? null,
    }).toPromise()
  }

  return (
    <ViewInputContext.Provider value={api}>
      <InspectFrameContext.Provider value={{ items: inspections, onClose: close }}>
        {children}
      </InspectFrameContext.Provider>
    </ViewInputContext.Provider>
  )
}

// BoundInspector is rendered inside PopoutRoot so a popped-out view can
// host the popups. With the view docked, they stay on the main page.
export function BoundInspector() {
  const frame = useContext(InspectFrameContext)
  const pop = usePopoutFrame()
  if (!frame) return null
  return <Inspector items={frame.items} onClose={frame.onClose} host={pop?.inspectorRoot ?? null} />
}

function inspectorKey(item: Inspection): string {
  if (item.kind === 'turtle') return `turtle-${item.who}`
  return `patch-${item.pxcor}-${item.pycor}-${item.pzcor ?? 0}`
}

export function Inspector({
  items,
  onClose,
  host = null,
}: {
  items: Inspection[]
  onClose: (item: Inspection) => void
  host?: HTMLElement | null
}) {
  const item = topInspection(items)
  const popupRef = useRef<HTMLElement>(null)
  const [offset, setOffset] = useState<InspectorOffset>({ x: 0, y: 0 })
  const drag = useRef<{ id: number; x: number; y: number; origin: InspectorOffset } | null>(null)
  const open = items.length > 0
  const wasOpen = useRef(false)

  useEffect(() => {
    if (!open) {
      wasOpen.current = false
      return
    }
    if (!wasOpen.current) {
      wasOpen.current = true
      setOffset({ x: 0, y: 0 })
    }
  }, [open])

  useEffect(() => {
    if (!item) return
    const onKey = (event: KeyboardEvent) => {
      if (event.key !== 'Escape' || event.defaultPrevented) return
      const target = event.target
      if (target instanceof Element && target.closest('.modal, .modal-back')) return
      event.preventDefault()
      onClose(item)
    }
    const view = inspectorViewWindow(host, window)
    view.addEventListener('keydown', onKey)
    return () => view.removeEventListener('keydown', onKey)
  }, [item, onClose, host])

  const viewWindow = inspectorViewWindow(host, window)
  const viewport = () => inspectorViewport(host, viewWindow)

  const place = (next: InspectorOffset) => {
    const box = popupRef.current?.getBoundingClientRect()
    const fitted = clampInspectorOffset(next, { width: box?.width ?? 0, height: box?.height ?? 0 }, viewport())
    setOffset(fitted)
    return fitted
  }

  useEffect(() => {
    if (!open) return
    const fit = () => {
      const box = popupRef.current?.getBoundingClientRect()
      if (!box) return
      setOffset((current) => clampInspectorOffset(current, box, inspectorViewport(host, inspectorViewWindow(host, window))))
    }
    fit()
    viewWindow.addEventListener('resize', fit)
    return () => viewWindow.removeEventListener('resize', fit)
  }, [open, host, viewWindow])

  const onTitleDown = (event: ReactPointerEvent<HTMLElement>) => {
    if (event.target instanceof Element && event.target.closest('.inspector-close')) return
    event.currentTarget.setPointerCapture(event.pointerId)
    drag.current = { id: event.pointerId, x: event.clientX, y: event.clientY, origin: offset }
  }

  const onTitleMove = (event: ReactPointerEvent<HTMLElement>) => {
    const active = drag.current
    if (!active || active.id !== event.pointerId) return
    place({ x: active.origin.x + event.clientX - active.x, y: active.origin.y + event.clientY - active.y })
  }

  const onTitleUp = (event: ReactPointerEvent<HTMLElement>) => {
    if (drag.current?.id === event.pointerId) drag.current = null
  }

  if (!item) return null
  const title = inspectorTitle(item)
  const titleId = `inspector-${inspectorKey(item)}`
  const popup = (
    <div className="inspector" aria-label="Agent inspector">
      <section
        ref={popupRef}
        className="inspector-popup"
        role="dialog"
        aria-labelledby={titleId}
        style={{
          maxHeight: inspectorMaxHeight,
          transform: `translate(calc(-50% + ${offset.x}px), calc(-50% + ${offset.y}px))`,
        }}
      >
        <header
          onPointerDown={onTitleDown}
          onPointerMove={onTitleMove}
          onPointerUp={onTitleUp}
          onPointerCancel={onTitleUp}
        >
          <h2 id={titleId}>{title}</h2>
          <button type="button" className="inspector-close" aria-label={`Close ${title}`} onClick={() => onClose(item)}>
            ×
          </button>
        </header>
        <div className="inspector-body">
          {item.dead ? (
            <p className="inspector-dead">This agent is dead.</p>
          ) : (
            <div className="inspector-vars">
              {groupInspectorVariables(item.variables).map((row) => (
                <div className="inspector-row" data-n={row.length} key={row.map((field) => field.name).join('|')}>
                  {row.map((field) => (
                    <label className="inspector-pair" key={field.name}>
                      <span className="inspector-name">{field.name}</span>
                      <input className="inspector-value" readOnly tabIndex={-1} value={field.value} />
                    </label>
                  ))}
                </div>
              ))}
            </div>
          )}
        </div>
      </section>
    </div>
  )
  // A popped-out view draws the popup in that window. Closing the pop-out
  // drops the host, so the same popup comes back to the main page.
  return host ? createPortal(popup, host) : popup
}
