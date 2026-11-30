import { createContext, useContext, useEffect, useMemo, useRef, useState, type PointerEvent as ReactPointerEvent, type ReactNode } from 'react'
import { createPortal } from 'react-dom'
import { client } from './api'
import { clampInspectorOffset, focusedInspectorPopup, groupInspectorVariables, inspectorAgentKey, inspectorMaxHeight, inspectorTitle, inspectorViewWindow, inspectorViewport, isInspectorCloseTarget, raiseInspectorPopup, reconcileInspectorPopups, type InspectorOffset, type InspectorPopup } from './inspectorLayout'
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
  mutation InspectAgent($id: ID!, $kind: String!, $who: Int, $pxcor: Int, $pycor: Int, $pzcor: Int, $separate: Boolean) {
    inspectAgent(sessionId: $id, kind: $kind, who: $who, pxcor: $pxcor, pycor: $pycor, pzcor: $pzcor, separate: $separate)
  }
`

const StopInspectingAgent = `
  mutation StopInspectingAgent($id: ID!, $kind: String!, $who: Int, $pxcor: Int, $pycor: Int, $pzcor: Int) {
    stopInspectingAgent(sessionId: $id, kind: $kind, who: $who, pxcor: $pxcor, pycor: $pycor, pzcor: $pzcor)
  }
`

type ViewInputApi = {
  mouse: (sample: MouseSample) => void
  inspect: (target: InspectTarget, separate?: boolean) => void
}

const ViewInputContext = createContext<ViewInputApi | null>(null)

const InspectFrameContext = createContext<{
  items: Inspection[]
  onClose: (item: Inspection) => void
  onFocus: (item: Inspection) => void
} | null>(null)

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
      inspect(target, separate = false) {
        const id = sessionRef.current
        if (!id) return
        void client.mutation(InspectAgent, { id, ...targetVars(target), separate }).toPromise()
      },
    }
  }, [])

  const agentVars = (item: Inspection) => ({
    kind: item.kind,
    who: item.who ?? null,
    pxcor: item.pxcor ?? null,
    pycor: item.pycor ?? null,
    pzcor: item.pzcor ?? null,
  })

  const close = (item: Inspection) => {
    if (!sessionId) return
    void client.mutation(StopInspectingAgent, { id: sessionId, ...agentVars(item) }).toPromise()
  }

  // Focusing a popup tells the server which one a later inspect replaces.
  const focus = (item: Inspection) => {
    if (!sessionId) return
    void client.mutation(InspectAgent, { id: sessionId, ...agentVars(item), separate: false }).toPromise()
  }

  return (
    <ViewInputContext.Provider value={api}>
      <InspectFrameContext.Provider value={{ items: inspections, onClose: close, onFocus: focus }}>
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
  return <Inspector items={frame.items} onClose={frame.onClose} onFocus={frame.onFocus} host={pop?.inspectorRoot ?? null} />
}

function sameInspectorPopups(left: readonly InspectorPopup[], right: readonly InspectorPopup[]): boolean {
  if (left.length !== right.length) return false
  return left.every((popup, index) => {
    const other = right[index]
    return !!other
      && popup.id === other.id
      && popup.key === other.key
      && popup.z === other.z
      && popup.offset.x === other.offset.x
      && popup.offset.y === other.offset.y
  })
}

export function Inspector({
  items,
  onClose,
  onFocus,
  host = null,
}: {
  items: Inspection[]
  onClose: (item: Inspection) => void
  onFocus: (item: Inspection) => void
  host?: HTMLElement | null
}) {
  const [popups, setPopups] = useState<InspectorPopup[]>([])
  const nextId = useRef(1)
  const nodes = useRef(new Map<number, HTMLElement>())
  const itemsRef = useRef(items)
  itemsRef.current = items
  const signature = items.map((item) => `${inspectorAgentKey(item)}:${item.focused ? 1 : 0}`).join('|')

  useEffect(() => {
    const agents = itemsRef.current.map((item) => ({ key: inspectorAgentKey(item), focused: item.focused === true }))
    setPopups((prev) => {
      const result = reconcileInspectorPopups(prev, agents, nextId.current)
      nextId.current = result.nextId
      return sameInspectorPopups(prev, result.popups) ? prev : result.popups
    })
  }, [signature])

  const frontKey = focusedInspectorPopup(popups)?.key ?? ''
  const onCloseRef = useRef(onClose)
  onCloseRef.current = onClose

  useEffect(() => {
    if (!frontKey) return
    const onKey = (event: KeyboardEvent) => {
      if (event.key !== 'Escape' || event.defaultPrevented) return
      const target = event.target
      if (target instanceof Element && target.closest('.modal, .modal-back')) return
      const item = itemsRef.current.find((entry) => inspectorAgentKey(entry) === frontKey)
      if (!item) return
      event.preventDefault()
      onCloseRef.current(item)
    }
    const view = inspectorViewWindow(host, window)
    view.addEventListener('keydown', onKey)
    return () => view.removeEventListener('keydown', onKey)
  }, [frontKey, host])

  useEffect(() => {
    if (popups.length === 0) return
    const fit = () => {
      const view = inspectorViewport(host, inspectorViewWindow(host, window))
      setPopups((prev) => {
        let changed = false
        const next = prev.map((popup) => {
          const box = nodes.current.get(popup.id)?.getBoundingClientRect()
          if (!box || box.width === 0) return popup
          const fitted = clampInspectorOffset(popup.offset, box, view)
          if (fitted.x === popup.offset.x && fitted.y === popup.offset.y) return popup
          changed = true
          return { ...popup, offset: fitted }
        })
        return changed ? next : prev
      })
    }
    fit()
    const view = inspectorViewWindow(host, window)
    view.addEventListener('resize', fit)
    return () => view.removeEventListener('resize', fit)
  }, [host, signature, popups.length])

  const focusKey = (key: string) => {
    const front = focusedInspectorPopup(popups)
    if (front?.key === key) return
    setPopups((prev) => raiseInspectorPopup(prev, key))
    const item = items.find((entry) => inspectorAgentKey(entry) === key)
    if (item) onFocus(item)
  }

  const movePopup = (id: number, offset: InspectorOffset) => {
    const box = nodes.current.get(id)?.getBoundingClientRect()
    const fitted = clampInspectorOffset(
      offset,
      { width: box?.width ?? 0, height: box?.height ?? 0 },
      inspectorViewport(host, inspectorViewWindow(host, window)),
    )
    setPopups((prev) => prev.map((popup) => (popup.id === id ? { ...popup, offset: fitted } : popup)))
  }

  if (popups.length === 0) return null
  const byKey = new Map(items.map((item) => [inspectorAgentKey(item), item]))
  const popup = (
    <div className="inspector" aria-label="Agent inspector">
      {popups.map((slot) => {
        const item = byKey.get(slot.key)
        if (!item) return null
        return (
          <InspectorWindow
            key={slot.id}
            popup={slot}
            item={item}
            register={(id, node) => {
              if (node) nodes.current.set(id, node)
              else nodes.current.delete(id)
            }}
            onClose={() => onClose(item)}
            onFocus={() => focusKey(slot.key)}
            onOffset={(offset) => movePopup(slot.id, offset)}
          />
        )
      })}
    </div>
  )
  // A popped-out view draws the popups in that window. Closing the pop-out
  // drops the host, so the same popups come back to the main page.
  return host ? createPortal(popup, host) : popup
}

function InspectorWindow({
  popup,
  item,
  onClose,
  onFocus,
  onOffset,
  register,
}: {
  popup: InspectorPopup
  item: Inspection
  onClose: () => void
  onFocus: () => void
  onOffset: (offset: InspectorOffset) => void
  register: (id: number, node: HTMLElement | null) => void
}) {
  const drag = useRef<{ id: number; x: number; y: number; origin: InspectorOffset } | null>(null)
  const title = inspectorTitle(item)
  const titleId = `inspector-${popup.id}`
  const onTitleDown = (event: ReactPointerEvent<HTMLElement>) => {
    if (isInspectorCloseTarget(event.target)) return
    event.currentTarget.setPointerCapture(event.pointerId)
    drag.current = { id: event.pointerId, x: event.clientX, y: event.clientY, origin: popup.offset }
  }
  const onTitleMove = (event: ReactPointerEvent<HTMLElement>) => {
    const active = drag.current
    if (!active || active.id !== event.pointerId) return
    onOffset({ x: active.origin.x + event.clientX - active.x, y: active.origin.y + event.clientY - active.y })
  }
  const onTitleUp = (event: ReactPointerEvent<HTMLElement>) => {
    if (drag.current?.id === event.pointerId) drag.current = null
  }
  return (
    <section
      ref={(node) => register(popup.id, node)}
      className="inspector-popup"
      role="dialog"
      aria-labelledby={titleId}
      style={{
        zIndex: popup.z,
        maxHeight: inspectorMaxHeight,
        transform: `translate(calc(-50% + ${popup.offset.x}px), calc(-50% + ${popup.offset.y}px))`,
      }}
      onPointerDown={(event) => {
        if (isInspectorCloseTarget(event.target)) return
        onFocus()
      }}
    >
      <header
        onPointerDown={onTitleDown}
        onPointerMove={onTitleMove}
        onPointerUp={onTitleUp}
        onPointerCancel={onTitleUp}
      >
        <h2 id={titleId}>{title}</h2>
        <button
          type="button"
          className="inspector-close"
          aria-label={`Close ${title}`}
          onPointerDown={(event) => {
            // The title bar captures the pointer to drag. In a popped-out
            // document that capture happens before this button's click.
            event.stopPropagation()
          }}
          onClick={onClose}
        >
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
  )
}
