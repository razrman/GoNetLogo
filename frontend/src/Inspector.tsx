import { createContext, useContext, useEffect, useMemo, useRef, type ReactNode } from 'react'
import { client } from './api'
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
      {children}
      <Inspector items={inspections} onClose={close} />
    </ViewInputContext.Provider>
  )
}

function inspectorKey(item: Inspection): string {
  if (item.kind === 'turtle') return `turtle-${item.who}`
  return `patch-${item.pxcor}-${item.pycor}-${item.pzcor ?? 0}`
}

export function Inspector({ items, onClose }: { items: Inspection[]; onClose: (item: Inspection) => void }) {
  if (items.length === 0) return null
  return (
    <aside className="inspector" aria-label="Agent inspector">
      {items.map((item) => (
        <section key={inspectorKey(item)}>
          <header>
            <strong>{item.dead ? `${item.title} (dead)` : item.title}</strong>
            <button type="button" onClick={() => onClose(item)}>Close</button>
          </header>
          {!item.dead && (
            <dl>
              {item.variables.map((variable) => (
                <div key={variable.name}>
                  <dt>{variable.name}</dt>
                  <dd>{variable.value}</dd>
                </div>
              ))}
            </dl>
          )}
        </section>
      ))}
    </aside>
  )
}
