// Operations follow schema/schema.graphqls. The browser never calls the
// interpreter; every read and write goes through this GraphQL API.
import {
  Client,
  cacheExchange,
  fetchExchange,
  subscriptionExchange,
} from 'urql'
import { createClient as createWS } from 'graphql-ws'

type ConnectionListener = (online: boolean) => void

let online = true
const connectionListeners = new Set<ConnectionListener>()

export function onConnection(listener: ConnectionListener) {
  connectionListeners.add(listener)
  listener(online)
  return () => {
    connectionListeners.delete(listener)
  }
}

export function reportConnection(next: boolean) {
  if (online === next) return
  online = next
  for (const listener of connectionListeners) listener(online)
}

const disconnectRe =
  /unexpected end of json input|failed to fetch|networkerror|network error|\[network\]|websocket|server disconnected|empty body|econnreset|econnrefused|load failed|fetch failed|\b50[234]\b/i

export function isDisconnectError(message: string | null | undefined) {
  return !!message && disconnectRe.test(message)
}

// reportDisconnect marks the UI offline when message is a dropped connection.
// Other errors stay with the caller.
export function reportDisconnect(message: string | null | undefined) {
  if (!isDisconnectError(message)) return false
  reportConnection(false)
  return true
}

function errorText(err: unknown) {
  if (err instanceof Error) return err.message
  if (typeof CloseEvent !== 'undefined' && err instanceof CloseEvent) {
    return err.reason || 'websocket closed'
  }
  return String(err)
}

const ws = createWS({
  url: () => {
    const proto = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
    return `${proto}//${window.location.host}/graphql`
  },
  retryAttempts: Infinity,
  shouldRetry: () => true,
  on: {
    connected: () => reportConnection(true),
    closed: () => reportConnection(false),
  },
})

export async function graphqlFetch(input: RequestInfo | URL, init?: RequestInit) {
  let res: Response
  try {
    // cache: no-store is after init so a caller cannot turn caching back on.
    // Widget YAML is read again after an edit. A cached GET of that query
    // is the document from model load, and Arrange would save it back.
    res = await fetch(input, { credentials: 'same-origin', ...init, cache: 'no-store' })
  } catch {
    reportConnection(false)
    throw new Error('Server disconnected')
  }
  if (res.status === 502 || res.status === 503 || res.status === 504) {
    reportConnection(false)
    throw new Error('Server disconnected')
  }
  if (res.ok && res.headers.get('content-length') === '0') {
    reportConnection(false)
    throw new Error('Server disconnected')
  }
  reportConnection(true)
  return res
}

export const client = new Client({
  url: '/graphql',
  fetch: graphqlFetch,
  // The default sends short queries as GET. The URL does not change when
  // the widgets do, so the browser can answer Arrange with the first
  // response, the one from model load.
  preferGetMethod: false,
  exchanges: [
    cacheExchange,
    subscriptionExchange({
      forwardSubscription(request) {
        return {
          subscribe(sink) {
            const unsubscribe = ws.subscribe(
              {
                query: request.query ?? '',
                variables: request.variables,
              },
              {
                next: (value) => {
                  // graphql-ws types extensions as unknown; urql wants its own ExecutionResult.
                  sink.next(value as never)
                },
                error: (err) => {
                  const message = errorText(err)
                  if (isDisconnectError(message) || (typeof CloseEvent !== 'undefined' && err instanceof CloseEvent)) {
                    reportConnection(false)
                    return
                  }
                  sink.error(err instanceof Error ? err : new Error(message))
                },
                complete: () => sink.complete(),
              },
            )
            return { unsubscribe }
          },
        }
      },
    }),
    fetchExchange,
  ],
})

export type LibraryEntry = {
  name: string
  path: string
  directory: boolean
}

export type LibraryListing = {
  path: string
  parent: string | null
  entries: LibraryEntry[]
  available: boolean
}

export const LibraryQuery = `
  query Library($path: String) {
    library(path: $path) {
      path
      parent
      available
      entries { name path directory }
    }
  }
`

const dynamicsFields = `
  dt
  definition
  source
  stocks { name initial allowNegative }
  flows { name expression source sink }
  converters { name expression constant }
`

const openedModelFields = `
  id
  modelName
  code
  widgetText
  info
  modelDir
  notes
  procedures
  dynamics {${dynamicsFields}}
  widgets { index kind display forever }
  world { threeD }
`

export const CreateSession = `
  mutation CreateSession($model: String!) {
    createSession(model: $model) {${openedModelFields}}
  }
`

export const ModelFileQuery = `
  query ModelFile($id: ID!) {
    modelFile(sessionId: $id) { filename source }
  }
`

export const WidgetYAML = `
  query WidgetYAML($id: ID!) {
    widgetYaml(sessionId: $id)
  }
`

export const SetWidgetYAML = `
  mutation SetWidgetYAML($id: ID!, $yaml: String!) {
    setWidgetYaml(sessionId: $id, yaml: $yaml) {
      ok
      error
      spec
    }
  }
`

export const SessionQuery = `
  query Session($id: ID!) {
    session(id: $id) {${openedModelFields}}
  }
`

export const LoadModel = `
  mutation LoadModel($id: ID!, $model: String!) {
    loadModel(sessionId: $id, model: $model) {${openedModelFields}}
  }
`

export const LoadModelFile = `
  mutation LoadModelFile($id: ID!, $path: String!) {
    loadModelFile(sessionId: $id, path: $path) {${openedModelFields}}
  }
`

export const SaveModel = `
  mutation SaveModel($id: ID!) {
    saveModel(sessionId: $id) {
      path
      modelName
      copied
      skipped
      session {${openedModelFields}}
    }
  }
`

export const LoadModelSource = `
  mutation LoadModelSource($id: ID!, $filename: String!, $source: String!) {
    loadModelSource(sessionId: $id, filename: $filename, source: $source) {${openedModelFields}}
  }
`

// hasProcedure is true when the compiled procedure list includes name.
// NetLogo procedure names are case-insensitive. This does not look at source text.
export function hasProcedure(procedures: readonly string[] | null | undefined, name: string) {
  const key = name.trim().toLowerCase()
  if (!key) return false
  return (procedures ?? []).some((proc) => proc.toLowerCase() === key)
}

export const SetCode = `
  mutation SetCode($id: ID!, $code: String!) {
    setCode(sessionId: $id, code: $code) { ok error session { procedures } }
  }
`

export const SetWidgets = `
  mutation SetWidgets($id: ID!, $text: String!) {
    setWidgets(sessionId: $id, text: $text) { ok error session { widgetText } }
  }
`

export const SetDynamics = `
  mutation SetDynamics($id: ID!, $definition: String!) {
    setDynamics(sessionId: $id, definition: $definition) {
      ok
      error
      session {
        procedures
        dynamics {${dynamicsFields}}
      }
    }
  }
`

export const SetDynamicsDt = `
  mutation SetDynamicsDt($id: ID!, $dt: String!) {
    setDynamicsDt(sessionId: $id, dt: $dt) {
      ok
      error
      session {
        procedures
        dynamics {${dynamicsFields}}
      }
    }
  }
`

export const RunCommand = `
  mutation RunCommand($id: ID!, $text: String!) {
    runCommand(sessionId: $id, text: $text) { ok output error }
  }
`

export const Setup = `
  mutation Setup($id: ID!) { setup(sessionId: $id) { id ticksStarted } }
`

export const Go = `
  mutation Go($id: ID!) { go(sessionId: $id) { id running } }
`

export const Stop = `
  mutation Stop($id: ID!) { stop(sessionId: $id) { id running } }
`

export const Step = `
  mutation Step($id: ID!) { step(sessionId: $id) { id ticks } }
`

export const PressButton = `
  mutation PressButton($id: ID!, $index: Int!) {
    pressButton(sessionId: $id, index: $index) { id running }
  }
`

export const SetSpeed = `
  mutation SetSpeed($id: ID!, $speed: Float!) {
    setSpeed(sessionId: $id, speed: $speed) { id speed }
  }
`

export const SetFrameRate = `
  mutation SetFrameRate($id: ID!, $fps: Int!) {
    setFrameRate(sessionId: $id, fps: $fps) { id frameRateCap }
  }
`

export const SetViewUpdates = `
  mutation SetViewUpdates($id: ID!, $mode: String!) {
    setViewUpdates(sessionId: $id, mode: $mode) { id }
  }
`

export const SetSlider = `
  mutation SetSlider($id: ID!, $index: Int!, $value: Float!) {
    setSlider(sessionId: $id, index: $index, value: $value) { id }
  }
`

export const SetSwitch = `
  mutation SetSwitch($id: ID!, $index: Int!, $on: Boolean!) {
    setSwitch(sessionId: $id, index: $index, on: $on) { id }
  }
`

export const SetChooser = `
  mutation SetChooser($id: ID!, $index: Int!, $current: Int!) {
    setChooser(sessionId: $id, index: $index, current: $current) { id }
  }
`

export const SetInput = `
  mutation SetInput($id: ID!, $index: Int!, $text: String!) {
    setInput(sessionId: $id, index: $index, text: $text) { id }
  }
`

export const WorldSettingsQuery = `
  query WorldSettings($id: ID!) {
    worldSettings(sessionId: $id) {
      minPxcor
      maxPxcor
      minPycor
      maxPycor
      minPzcor
      maxPzcor
      patchSize
      wrapX
      wrapY
      wrapZ
      threeD
      rngSeed
      seedOverride
      viewUpdates
    }
  }
`

export const SetWorld = `
  mutation SetWorld(
    $id: ID!
    $minPxcor: Int!
    $maxPxcor: Int!
    $minPycor: Int!
    $maxPycor: Int!
    $patchSize: Float!
    $wrapX: Boolean!
    $wrapY: Boolean!
    $minPzcor: Int
    $maxPzcor: Int
    $wrapZ: Boolean
    $rngSeed: String
    $seedOverride: Boolean
  ) {
    setWorld(
      sessionId: $id
      minPxcor: $minPxcor
      maxPxcor: $maxPxcor
      minPycor: $minPycor
      maxPycor: $maxPycor
      patchSize: $patchSize
      wrapX: $wrapX
      wrapY: $wrapY
      minPzcor: $minPzcor
      maxPzcor: $maxPzcor
      wrapZ: $wrapZ
      rngSeed: $rngSeed
      seedOverride: $seedOverride
    ) { id procedures }
  }
`

export const SetSeedOverride = `
  mutation SetSeedOverride($id: ID!, $on: Boolean!) {
    setSeedOverride(sessionId: $id, on: $on) { id }
  }
`

export const GenerateRngSeed = `
  mutation GenerateRngSeed($id: ID!) {
    generateRngSeed(sessionId: $id)
  }
`

export const Frames = `
  subscription Frames($id: ID!) {
    frames(sessionId: $id) {
      sessionId
      ticks
      ticksStarted
      tps
      timer
      frameRateCap
      droppedFrames
      droppedSlow
      publishedFps
      running
      speed
      log
      hasOutput
      outputAppend
      outputPartial
      outputReset
      outputEpoch
      outputSeq
      widgets {
        index
        kind
        display
        variable
        forever
        disabled
        min
        max
        value
        step
        units
        on
        reading
        choices
        current
        text
        x
        y
        width
        height
        fontSize
        description
      }
      world {
        minPxcor
        maxPxcor
        minPycor
        maxPycor
        width
        height
        depth
        minPzcor
        maxPzcor
        patchSize
        wrapX
        wrapY
        wrapZ
        threeD
        rngSeed
        seedOverride
        viewUpdates
        viewX
        viewY
        viewWidth
        viewHeight
        voxels
        observer { x y z targetX targetY targetZ revision }
        perspective
        subject
        subjectX
        subjectY
        subjectZ
        labelFont
        shapes {
          name
          rotatable
          elements { kind filled marked r g b points x y w h }
        }
        patchColors
        drawing { pen erase x y z x2 y2 z2 heading pitch roll size shape r g b }
        drawingInk
        drawingInkWidth
        drawingInkHeight
        labels { who px py lx ly z text r g b }
        turtles { who x y z heading pitch roll size shape hidden r g b }
        links { x1 y1 z1 x2 y2 z2 hidden r g b }
      }
      plots {
        index
        name
        xLabel
        yLabel
        xMin
        xMax
        yMin
        yMax
        autoPlot
        legend
        error
        pens { name r g b mode interval }
      }
      plotAppend {
        plotIndex
        penIndex
        epoch
        seq
        reset
        points { x y down }
      }
      sounds { kind instrument note velocity duration delay drum at channel detune mod gain }
      inspections {
        kind
        who
        pxcor
        pycor
        pzcor
        title
        dead
        focused
        variables { name value }
      }
    }
  }
`
