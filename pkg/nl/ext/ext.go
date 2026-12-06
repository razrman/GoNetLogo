// Package ext is the registry of Go extension packages.
//
// An extension lives in its own package (for example pkg/nl/ext/table) and
// registers its primitives from init. The compiler and the runtime look
// names up here. A primitive is written name:prim, and it is visible only
// after the model declares that extension.
package ext

// Kind is a command or a reporter.
type Kind int

const (
	Command Kind = iota
	Reporter
)

// Prim is one extension primitive. Name does not include the extension
// prefix: the table extension registers "make", and the language spells
// it table:make. Argc is the number of arguments. RepTask means the last
// argument is a reporter task, including a bracket block.
type Prim struct {
	Name    string
	Argc    int
	Kind    Kind
	RepTask bool
	// Run executes the primitive. args are host values. A command returns
	// a nil result. A reporter returns a host value.
	Run func(ctx Context, args []any) (any, error)
}

// Extension is one named package of primitives.
type Extension struct {
	Name  string
	Prims []Prim
}

// Context is the host language, seen from an extension. Values passed
// through it are the host's own values; extensions do not inspect them
// except through these methods.
type Context interface {
	TypeName(v any) string
	Dump(v any) string
	Equals(a, b any) bool

	Number(n float64) any
	Bool(b bool) any
	String(s string) any
	List(items []any) any
	Nobody() any
	Wrap(kind string, obj any) any

	AsNumber(v any) (float64, bool)
	AsInt(v any) (int, bool)
	AsString(v any) (string, bool)
	AsBool(v any) (bool, bool)
	AsList(v any) ([]any, bool)
	IsAgentset(v any) bool
	IsNobody(v any) bool
	Unwrap(v any, kind string) (any, bool)
	ValidKey(v any) bool

	Agents(set any) []any
	AgentsetLike(sample any, agents []any) any
	// RunReporter runs a reporter task. self is the agent the task runs as,
	// or nil. args are the task inputs.
	RunReporter(task any, self any, args []any) (any, error)

	ReadFile(path string) ([]byte, error)
	WriteFile(path string, data []byte) error

	WorldBounds() (minX, maxX, minY, maxY int)
	// SetPatchColor paints one patch. netLogo true stores the nearest
	// NetLogo color number. false stores the RGB color.
	SetPatchColor(px, py, r, g, b int, netLogo bool)
	BlitDrawing(w, h int, rgba []byte, x, y int) error
	RenderView() (w, h int, rgba []byte, err error)
	PatchSize() float64

	Resource(name string) (string, bool)
	ResourceNames() []string
	ImportWorld(text string) error

	EmitSound(kind string, instrument, note, velocity, drum int, duration, delay float64)
	// EmitPerformance is EmitSound plus the channel, detune in cents,
	// mod-wheel position, and a loudness gain. gain 1 is unity.
	EmitPerformance(kind string, instrument, note, velocity, drum, channel int, duration, delay, detune, mod, gain float64)
}

var registry = map[string]Extension{}

// Register adds an extension. A later registration of the same name replaces it.
func Register(e Extension) {
	registry[e.Name] = e
}

// Known reports whether name is a registered extension.
func Known(name string) bool {
	_, ok := registry[name]
	return ok
}

// Get returns a registered extension.
func Get(name string) (Extension, bool) {
	e, ok := registry[name]
	return e, ok
}

// Lookup returns one primitive of a registered extension.
func Lookup(extension, prim string) (Prim, bool) {
	e, ok := registry[extension]
	if !ok {
		return Prim{}, false
	}
	for _, p := range e.Prims {
		if p.Name == prim {
			return p, true
		}
	}
	return Prim{}, false
}
