export type Widget = {
  index: number
  kind: string
  display: string
  variable: string | null
  forever: boolean
  disabled: boolean
  min: number | null
  max: number | null
  value: number | null
  step: number | null
  units: string | null
  on: boolean | null
  reading: string | null
  choices: string[] | null
  current: number | null
  text: string | null
  x: number
  y: number
  width: number
  height: number
  fontSize: number
  description?: string
}

export type DrawingMark = {
  pen: boolean
  erase: boolean
  x: number
  y: number
  // zcor of the stroke. 0 in a 2D world.
  z: number
  x2: number
  y2: number
  z2: number
  heading: number
  pitch?: number
  roll?: number
  size: number
  shape: string
  r: number
  g: number
  b: number
}

export type AgentLabel = {
  who: number | null
  px: number | null
  py: number | null
  lx: number | null
  ly: number | null
  // Turtle zcor, link midpoint z, or patch pzcor. 0 in a 2D world.
  z: number
  text: string
  r: number
  g: number
  b: number
}

export type Turtle = {
  who: number
  x: number
  y: number
  // zcor, pitch, and roll; 0 in a 2D world.
  z?: number
  heading: number
  pitch?: number
  roll?: number
  size: number
  shape: string
  hidden: boolean
  r: number
  g: number
  b: number
}
export type Link = {
  x1: number
  y1: number
  z1?: number
  x2: number
  y2: number
  z2?: number
  hidden: boolean
  r: number
  g: number
  b: number
}

export type WorldView = {
  minPxcor: number
  maxPxcor: number
  minPycor: number
  maxPycor: number
  patchSize: number
  wrapX: boolean
  wrapY: boolean
  // Present on a 3D world. A 2D world omits them or leaves them at 0 / false.
  minPzcor?: number
  maxPzcor?: number
  wrapZ?: boolean
  // True for a NetLogo 3D world, including one whose Z bounds are both 0.
  threeD?: boolean
  // Unsigned decimal RNG seed, 0..4294967295. Omitted when this change does not reseed.
  rngSeed?: string
  // Session seed override. When true, the server applies rngSeed before every setup.
  seedOverride?: boolean
  // "ticks" or "continuous". Omitted until the server sends it.
  viewUpdates?: string
}

export type ShapeElement = {
  kind: string
  filled: boolean
  marked: boolean
  r: number
  g: number
  b: number
  points: number[]
  x: number
  y: number
  w: number
  h: number
}

export type TurtleShape = {
  name: string
  rotatable: boolean
  elements: ShapeElement[]
}

// The NetLogo 3D observer camera. revision changes only on observer
// camera commands.
export type Observer3D = {
  x: number
  y: number
  z: number
  targetX: number
  targetY: number
  targetZ: number
  revision: number
}

export type World = WorldView & {
  width: number
  height: number
  // Interface position of the view, in the same pixels as a widget.
  // Zero when the file did not specify a box.
  viewX?: number
  viewY?: number
  viewWidth?: number
  viewHeight?: number
  // Patch layers: 1 for a 2D world. A 3D world (depth > 1) is drawn by
  // WorldView3D from voxels, turtle z/pitch/roll, and link z.
  depth?: number
  // Non-black 3D patches, base64: int16 LE pxcor, pycor, pzcor, then r, g, b, a.
  voxels?: string
  observer?: Observer3D | null
  // follow, ride, watch, or empty. subject is the turtle's who.
  perspective?: string
  subject?: number | null
  // World position of the followed, ridden, or watched agent.
  // A patch is at its center. Null when perspective is empty.
  subjectX?: number | null
  subjectY?: number | null
  subjectZ?: number | null
  labelFont: number
  shapes: TurtleShape[]
  patchColors: string
  drawing: DrawingMark[]
  // RGBA bytes from bitmap:copy-to-drawing, base64. Empty when none.
  drawingInk?: string
  drawingInkWidth?: number
  drawingInkHeight?: number
  labels: AgentLabel[]
  turtles: Turtle[]
  links: Link[]
}

export type Frame = {
  sessionId: string
  ticks: number | null
  ticksStarted: boolean
  tps: number
  timer: string
  frameRateCap: number
  droppedFrames: number
  droppedSlow: number
  publishedFps: number
  running: boolean
  speed: number
  log: string[]
  hasOutput: boolean
  outputAppend: string[]
  outputPartial: string
  outputReset: boolean
  outputEpoch: number
  outputSeq: number
  widgets: Widget[]
  world: World
  plots: PlotView[]
  plotAppend: PlotPenDelta[]
  sounds?: SoundEvent[]
  inspections?: Inspection[]
}

export type SoundEvent = {
  kind: string
  instrument: number
  note: number
  velocity: number
  duration: number
  delay?: number
  drum: number
  at?: number
  channel?: number
  detune?: number
  mod?: number
  gain?: number
}

export type InspectionVar = {
  name: string
  value: string
}

export type Inspection = {
  kind: string
  who?: number | null
  pxcor?: number | null
  pycor?: number | null
  pzcor?: number | null
  title: string
  dead: boolean
  focused?: boolean
  variables: InspectionVar[]
}

export type PlotPoint = {
  x: number
  y: number
  down: boolean
}

export type PlotPenView = {
  name: string
  r: number
  g: number
  b: number
  mode: string
  interval: number
}

export type PlotView = {
  index: number
  name: string
  xLabel: string
  yLabel: string
  xMin: number
  xMax: number
  yMin: number
  yMax: number
  autoPlot: boolean
  legend: boolean
  error: string
  pens: PlotPenView[]
}

export type PlotPenDelta = {
  plotIndex: number
  penIndex: number
  epoch: number
  seq: number
  reset: boolean
  points: PlotPoint[]
}

export type DynamicsStock = {
  name: string
  initial: string
  allowNegative: boolean
}

export type DynamicsFlow = {
  name: string
  expression: string
  source: string
  sink: string
}

export type DynamicsConverter = {
  name: string
  expression: string
  constant: boolean
}

// One System Dynamics diagram. Null on SessionInfo when the file has none.
export type SystemDynamics = {
  dt: string
  definition: string
  source: string
  stocks: DynamicsStock[]
  flows: DynamicsFlow[]
  converters: DynamicsConverter[]
}

export type SessionInfo = {
  id: string
  modelName: string
  code: string
  widgetText: string
  info: string
  modelDir: string | null
  notes: string[]
  procedures: string[]
  widgets: { index: number; kind: string; display: string; forever: boolean }[]
  dynamics: SystemDynamics | null
  world?: { threeD: boolean }
}
