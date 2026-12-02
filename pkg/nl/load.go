package nl

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// Section separator used by the classic .nlogo text format.
const sectionSep = "@#$#@#$#@"

// ViewSpec is the world geometry stored in a model's view widget.
type ViewSpec struct {
	MinPxcor, MaxPxcor int
	MinPycor, MaxPycor int
	// MinPzcor and MaxPzcor are the Z bounds of a 3D view. A 2D view
	// leaves them at 0.
	MinPzcor, MaxPzcor int
	WrapX, WrapY       bool
	// WrapZ is the file's Z wrapping flag. NetLogo 3D worlds always wrap,
	// so the world ignores it; it is kept for display.
	WrapZ     bool
	PatchSize float64
	// FontSize is the label point size drawn at PatchSize. Zero means
	// NetLogo's default of 10.
	FontSize int
	Set      bool
	// Is3D marks a NetLogo 3D view (view3d in .nlogox3d, or a .nlogo3d file).
	Is3D bool
	// UpdateMode is UpdateContinuous (0) or UpdateOnTicks (1). The classic
	// file stores it on graphics-window line 21. .nlogox uses updateMode.
	// On ticks, the view changes at tick, reset-ticks, tick-advance, display,
	// and when a button or command finishes. Continuous redraws while the
	// button runs. A missing value stays continuous.
	UpdateMode int
	// X, Y, W, and H are the view's box on the Interface tab, in the same
	// pixels as a widget. Zero when the file did not specify one.
	X, Y, W, H int
	// Description is the optional note on the view, same as a widget.
	Description string
	// TickLabel is the tick counter caption, such as "ticks". Empty when
	// the file has none.
	TickLabel string
	// UpdateModeStored is false for a classic 3D graphics window, which
	// keeps min-pzcor on the line a 2D file uses for the update mode.
	UpdateModeStored bool
}

const (
	// UpdateContinuous redraws the view while a button is running.
	UpdateContinuous = 0
	// UpdateOnTicks is NetLogo's "on ticks" view. States inside a
	// procedure are not drawn.
	UpdateOnTicks = 1
)

// Depth is the number of patch layers. It is 1 for a 2D view.
func (v ViewSpec) Depth() int {
	if !v.Is3D {
		return 1
	}
	return v.MaxPzcor - v.MinPzcor + 1
}

// DefaultView is NetLogo's default world: -16..16, wrapping, patch size 13.
func DefaultView() ViewSpec {
	return ViewSpec{MinPxcor: -16, MaxPxcor: 16, MinPycor: -16, MaxPycor: 16, WrapX: true, WrapY: true, PatchSize: 13, FontSize: 10, Set: true}
}

// Widget is one interface widget. A plot widget's pens and ranges are in
// the plot fields; the interpreter copies them onto the VM.
type Widget struct {
	Kind string // button, slider, switch, monitor, chooser, input, note, plot, output
	X, Y int
	W, H int
	// Description is a short optional note. Empty when the file has none.
	Description string
	Display     string
	Variable    string
	Source      string
	Forever     bool
	// Agent is observer, turtle, patch, or link.
	Agent             string
	Min, Max          float64
	Value             float64
	Step              float64
	On                bool
	Choices           []Value
	Current           int
	Units             string
	Precision         int
	InputType         string
	Text              string
	DisableUntilTicks bool
	// FontSize is the output widget's point size. Other widgets leave it 0.
	FontSize int
	// Plot widget. XMin/XMax/YMin/YMax are the starting ranges. AutoPlot
	// grows them when a pen-down sample falls outside.
	XLabel, YLabel        string
	XMin, XMax            float64
	YMin, YMax            float64
	AutoPlot, Legend      bool
	PlotSetup, PlotUpdate string
	Pens                  []PlotPenSpec
}

// FileModel is a program plus the widgets parsed from a .nlogo or .nlogox file.
type FileModel struct {
	Name    string
	Code    string
	View    ViewSpec
	Widgets []Widget
	// Shapes is the turtle shape library from the file. Nil when the
	// file has no shapes section; the world then keeps DefaultShapes.
	Shapes *ShapeList
	// Info is the model's Info tab as Markdown. Empty when the file
	// has no info section or the section is blank.
	Info string
	// Notes lists widgets this loader does not run.
	Notes []string
	Path  string
	// Is3D selects NetLogo 3D: the code compiles in the 3D dialect and the
	// world gets a Z axis.
	Is3D bool
	// Dynamics is the stock-and-flow diagram from the file. Nil when the
	// model has no System Dynamics section. Compile turns it into
	// system-dynamics-setup, system-dynamics-go, system-dynamics-do-plot,
	// and the stock and flow reporters.
	Dynamics *SystemDynamics
	// Resources are files bundled in a .nlogox <resources> section.
	// Data is the text resource:get reports: raw text for text types,
	// and the base64 payload for images and other binary types.
	Resources []Resource
}

// Is3DModelFile reports whether a file name has a NetLogo 3D extension.
func Is3DModelFile(name string) bool {
	ext := modelExt(name)
	return ext == ".nlogo3d" || ext == ".nlogox3d"
}

// LoadFile reads a .nlogo, .nlogox, .nlogo3d, or .nlogox3d model.
func LoadFile(path string) (*FileModel, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	m, err := ParseModel(path, string(b))
	if err != nil {
		return nil, err
	}
	m.Path = path
	return m, nil
}

// ParseModel accepts a .nlogo document, a .nlogox document, or bare NetLogo code.
// The text decides when it is clearly one format. The filename extension is
// the tie-breaker, and it also selects a parser when the text has neither
// the classic section separator nor an XML model tag.
//
// A .nlogo3d or .nlogox3d extension, a view3d element, or a "NetLogo 3D"
// version string makes the model 3D.
func ParseModel(name, content string) (*FileModel, error) {
	m, err := parseModelFormat(name, content)
	if err != nil {
		return nil, err
	}
	if Is3DModelFile(name) || m.View.Is3D {
		m.Is3D = true
		m.View.Is3D = true
	}
	return m, nil
}

func parseModelFormat(name, content string) (*FileModel, error) {
	trim := strings.TrimSpace(content)
	ext := modelExt(name)
	xmlExt := ext == ".nlogox" || ext == ".nlogox3d"
	hasSep := strings.Contains(content, sectionSep)
	looksXML := strings.HasPrefix(trim, "<?xml") || strings.HasPrefix(trim, "<model") || strings.Contains(trim, "<model ")
	// A .nlogox file whose code happens to contain the section separator
	// stays XML. Any other file with the separator is the classic text format.
	if hasSep && !(looksXML && xmlExt) {
		return parseNLogo(name, content)
	}
	if looksXML || xmlExt {
		return parseNLogoX(name, content)
	}
	if ext == ".nlogo" || ext == ".nlogo3d" {
		return parseNLogo(name, content)
	}
	return &FileModel{Name: name, Code: content, View: DefaultView()}, nil
}

// ReplaceModelCode writes code into a model file and leaves the widgets,
// info, and shapes as they are. Classic files keep the section separator
// layout. XML files keep the code element and store the text as CDATA.
func ReplaceModelCode(source, code string) (string, error) {
	if strings.TrimSpace(source) == "" {
		return "", fmt.Errorf("model is empty")
	}
	if ModelTextIsXML(source) || strings.Contains(source, "<code") {
		return replaceXMLCode(source, code)
	}
	return replaceClassicCode(source, code)
}

func replaceClassicCode(source, code string) (string, error) {
	nl := "\n"
	if strings.Contains(source, "\r\n") {
		nl = "\r\n"
	}
	norm := strings.ReplaceAll(source, "\r\n", "\n")
	parts := strings.Split(norm, sectionSep)
	if len(parts) < 2 {
		return "", fmt.Errorf("model has no widget section")
	}
	parts[0] = code
	out := strings.Join(parts, sectionSep)
	if nl == "\r\n" {
		out = strings.ReplaceAll(out, "\n", "\r\n")
	}
	return out, nil
}

var xmlCodeOpen = regexp.MustCompile(`(?i)<code\b[^>]*>`)

func replaceXMLCode(source, code string) (string, error) {
	loc := xmlCodeOpen.FindStringIndex(source)
	if loc == nil {
		return "", fmt.Errorf("model has no code")
	}
	rest := source[loc[1]:]
	closeRel := strings.Index(strings.ToLower(rest), "</code>")
	if closeRel < 0 {
		return "", fmt.Errorf("model has no code")
	}
	body := code
	if strings.Contains(body, "]]>") {
		body = strings.ReplaceAll(body, "]]>", "]]]]><![CDATA[>")
	}
	return source[:loc[1]] + "<![CDATA[" + body + "]]>" + rest[closeRel:], nil
}

func modelExt(name string) string {
	name = strings.ReplaceAll(name, "\\", "/")
	if i := strings.LastIndex(name, "/"); i >= 0 {
		name = name[i+1:]
	}
	if i := strings.LastIndex(name, "."); i >= 0 {
		return strings.ToLower(name[i:])
	}
	return ""
}

func parseNLogo(name, content string) (*FileModel, error) {
	parts := strings.Split(content, sectionSep)
	code := ""
	if len(parts) > 0 {
		code = parts[0]
	}
	widgets := ""
	if len(parts) > 1 {
		widgets = parts[1]
	}
	m := &FileModel{Name: name, Code: code, View: DefaultView()}
	// Sections, in order: code, widgets, info, turtle shapes, version.
	// Info is the Markdown after the second separator.
	if len(parts) > 2 {
		m.Info = cleanInfo(parts[2])
	}
	// Section 4 is the version line, "NetLogo 3D 6.4.0" for a 3D model.
	m.Is3D = Is3DModelFile(name) || (len(parts) > 4 && strings.Contains(parts[4], "NetLogo 3D"))
	if strings.TrimSpace(widgets) != "" {
		if err := parseWidgetSection(m, widgets); err != nil {
			return nil, err
		}
	}
	if len(parts) > 3 {
		if lib := ParseVectorShapes(parts[3]); lib.Len() > 0 {
			m.Shapes = lib
		}
	}
	// Section 6 is the System Dynamics diagram. Earlier sections are code,
	// widgets, info, turtle shapes, version, and preview commands.
	if len(parts) > 6 {
		sd, err := parseSDSection(parts[6])
		if err != nil {
			return nil, err
		}
		m.Dynamics = sd
	}
	if !m.View.Set {
		m.View = DefaultView()
	}
	return m, nil
}

func parseWidgetSection(m *FileModel, section string) error {
	lines := strings.Split(strings.ReplaceAll(section, "\r\n", "\n"), "\n")
	var block []string
	blockLine := 1
	flush := func() error {
		if len(block) == 0 {
			return nil
		}
		// Drop a trailing empty line that split may have kept inside the block.
		for len(block) > 0 && strings.TrimSpace(block[len(block)-1]) == "" {
			block = block[:len(block)-1]
		}
		if len(block) == 0 {
			return nil
		}
		err := parseWidgetBlock(m, block)
		start := blockLine
		block = nil
		if err != nil {
			return fmt.Errorf("line %d: %w", start, err)
		}
		return nil
	}
	for i, line := range lines {
		if strings.TrimSpace(line) == "" {
			if err := flush(); err != nil {
				return err
			}
			continue
		}
		if len(block) == 0 {
			blockLine = i + 1
		}
		block = append(block, line)
	}
	return flush()
}

func parseWidgetBlock(m *FileModel, lines []string) error {
	kind := strings.ToUpper(strings.TrimSpace(lines[0]))
	switch kind {
	case "GRAPHICS-WINDOW":
		v, err := parseViewLines(lines)
		if err != nil {
			return err
		}
		if m.Is3D {
			parseView3DLines(&v, lines)
		} else if lineAt(lines, 21) == "1" {
			// 2D line 21 is the update mode. 1 is "on ticks". A 3D file
			// stores min-pzcor there instead.
			v.UpdateMode = UpdateOnTicks
		}
		if !m.Is3D {
			v.UpdateModeStored = true
		}
		v.TickLabel = tickLabelFromLines(lines)
		v.Description = widgetDescription(lines)
		ensure3DViewBox(&v)
		m.View = v
	case "BUTTON":
		w, err := parseButtonLines(lines)
		if err != nil {
			return err
		}
		m.Widgets = append(m.Widgets, finishWidget(w, lines))
	case "SLIDER":
		w, err := parseSliderLines(lines)
		if err != nil {
			return err
		}
		m.Widgets = append(m.Widgets, finishWidget(w, lines))
	case "SWITCH":
		w, err := parseSwitchLines(lines)
		if err != nil {
			return err
		}
		m.Widgets = append(m.Widgets, finishWidget(w, lines))
	case "MONITOR":
		w, err := parseMonitorLines(lines)
		if err != nil {
			return err
		}
		m.Widgets = append(m.Widgets, finishWidget(w, lines))
	case "CHOOSER":
		w, err := parseChooserLines(lines)
		if err != nil {
			return err
		}
		m.Widgets = append(m.Widgets, finishWidget(w, lines))
	case "INPUTBOX":
		w, err := parseInputLines(lines)
		if err != nil {
			return err
		}
		m.Widgets = append(m.Widgets, finishWidget(w, lines))
	case "TEXTBOX":
		x, y, w, h := boxFromLines(lines)
		m.Widgets = append(m.Widgets, finishWidget(Widget{
			Kind: "note", Display: optUnescape(lineAt(lines, 5)),
			X: x, Y: y, W: w, H: h, FontSize: atoi(lineAt(lines, 6)),
		}, lines))
	case "PLOT":
		m.Widgets = append(m.Widgets, finishWidget(parsePlotLines(lines), lines))
	case "OUTPUT":
		m.Widgets = append(m.Widgets, finishWidget(parseOutputLines(lines), lines))
	default:
		m.Notes = append(m.Notes, "skipped widget "+kind)
	}
	return nil
}

func parseViewLines(lines []string) (ViewSpec, error) {
	// Layout follows NetLogo's ViewReader: patch size, wrapping, then pcor bounds.
	ps := atof(lineAt(lines, 7))
	if ps <= 0 {
		ps = 13
	}
	x, y, w, h := boxFromLines(lines)
	v := ViewSpec{
		X: x, Y: y, W: w, H: h,
		WrapX:     lineAt(lines, 14) == "1",
		WrapY:     lineAt(lines, 15) == "1",
		MinPxcor:  atoi(lineAt(lines, 17)),
		MaxPxcor:  atoi(lineAt(lines, 18)),
		MinPycor:  atoi(lineAt(lines, 19)),
		MaxPycor:  atoi(lineAt(lines, 20)),
		PatchSize: ps,
		FontSize:  atoi(lineAt(lines, 9)),
		Set:       true,
	}
	if v.MaxPxcor < v.MinPxcor || v.MaxPycor < v.MinPycor {
		return ViewSpec{}, fmt.Errorf("view has an empty world")
	}
	return v, nil
}

// parseView3DLines reads the Z bounds of a classic .nlogo3d view. NetLogo
// 3D writes min-pzcor and max-pzcor right after max-pycor, on lines 21
// and 22, where the 2D format has the update mode and tick counter flag.
// Bounds that do not contain the origin fall back to a single layer.
func parseView3DLines(v *ViewSpec, lines []string) {
	v.Is3D = true
	v.WrapX, v.WrapY, v.WrapZ = true, true, true
	minZ, errMin := strconv.Atoi(lineAt(lines, 21))
	maxZ, errMax := strconv.Atoi(lineAt(lines, 22))
	if errMin != nil || errMax != nil || minZ > 0 || maxZ < 0 {
		minZ, maxZ = 0, 0
	}
	v.MinPzcor, v.MaxPzcor = minZ, maxZ
}

func parseButtonLines(lines []string) (Widget, error) {
	display := optString(lineAt(lines, 5))
	source := unescapeLogo(optString(lineAt(lines, 6)))
	if display == "" {
		display = firstLine(source)
	}
	agent := strings.ToLower(lineAt(lines, 10))
	if agent == "" {
		agent = "observer"
	}
	x, y, w, h := boxFromLines(lines)
	return Widget{
		Kind:              "button",
		X:                 x,
		Y:                 y,
		W:                 w,
		H:                 h,
		Display:           display,
		Source:            source,
		Forever:           lineAt(lines, 7) == "T",
		Agent:             agent,
		DisableUntilTicks: lineAt(lines, 15) == "0",
	}, nil
}

func parseSliderLines(lines []string) (Widget, error) {
	variable := optString(lineAt(lines, 6))
	display := optString(lineAt(lines, 5))
	if display == "" {
		display = variable
	}
	x, y, w, h := boxFromLines(lines)
	return Widget{
		Kind:     "slider",
		X:        x,
		Y:        y,
		W:        w,
		H:        h,
		Display:  display,
		Variable: strings.ToLower(variable),
		Min:      atof(lineAt(lines, 7)),
		Max:      atof(lineAt(lines, 8)),
		Value:    atof(lineAt(lines, 9)),
		Step:     atof(lineAt(lines, 10)),
		Units:    optString(lineAt(lines, 12)),
	}, nil
}

func parseSwitchLines(lines []string) (Widget, error) {
	// The on/off line is inverted in the file: "0" means on.
	variable := optString(lineAt(lines, 6))
	display := optString(lineAt(lines, 5))
	if display == "" {
		display = variable
	}
	x, y, w, h := boxFromLines(lines)
	return Widget{
		Kind:     "switch",
		X:        x,
		Y:        y,
		W:        w,
		H:        h,
		Display:  display,
		Variable: strings.ToLower(variable),
		On:       lineAt(lines, 7) == "0",
	}, nil
}

func parseMonitorLines(lines []string) (Widget, error) {
	display := optString(lineAt(lines, 5))
	source := unescapeLogo(optString(lineAt(lines, 6)))
	if display == "" {
		display = source
	}
	prec := atoi(lineAt(lines, 7))
	if lineAt(lines, 7) == "" {
		prec = 17
	}
	x, y, w, h := boxFromLines(lines)
	return Widget{
		Kind:      "monitor",
		X:         x,
		Y:         y,
		W:         w,
		H:         h,
		Display:   display,
		Source:    source,
		Precision: prec,
	}, nil
}

func parseChooserLines(lines []string) (Widget, error) {
	variable := optString(lineAt(lines, 6))
	display := unescapeLogo(optString(lineAt(lines, 5)))
	if display == "" {
		display = variable
	}
	choices := parseChoiceList(lineAt(lines, 7))
	cur := atoi(lineAt(lines, 8))
	if cur < 0 || cur >= len(choices) {
		cur = 0
	}
	x, y, w, h := boxFromLines(lines)
	return Widget{
		Kind:     "chooser",
		X:        x,
		Y:        y,
		W:        w,
		H:        h,
		Display:  display,
		Variable: strings.ToLower(variable),
		Choices:  choices,
		Current:  cur,
	}, nil
}

func parseInputLines(lines []string) (Widget, error) {
	variable := optString(lineAt(lines, 5))
	raw := lineAt(lines, 6)
	text := ""
	if raw != "NIL" {
		text = unescapeLogo(raw)
	}
	typ := lineAt(lines, 9)
	x, y, bw, bh := boxFromLines(lines)
	w := Widget{
		Kind:      "input",
		X:         x,
		Y:         y,
		W:         bw,
		H:         bh,
		Display:   variable,
		Variable:  strings.ToLower(variable),
		Text:      text,
		InputType: typ,
	}
	if typ == "Number" || typ == "Color" {
		w.Value = atof(text)
	}
	return w, nil
}

func parseChoiceList(s string) []Value {
	var out []Value
	i := 0
	for i < len(s) {
		for i < len(s) && (s[i] == ' ' || s[i] == '\t') {
			i++
		}
		if i >= len(s) {
			break
		}
		if s[i] == '"' {
			j := i + 1
			var b strings.Builder
			for j < len(s) {
				if s[j] == '\\' && j+1 < len(s) {
					b.WriteByte(s[j+1])
					j += 2
					continue
				}
				if s[j] == '"' {
					j++
					break
				}
				b.WriteByte(s[j])
				j++
			}
			out = append(out, Str(b.String()))
			i = j
			continue
		}
		j := i
		for j < len(s) && s[j] != ' ' && s[j] != '\t' {
			j++
		}
		tok := s[i:j]
		i = j
		switch strings.ToLower(tok) {
		case "true":
			out = append(out, Bool(true))
		case "false":
			out = append(out, Bool(false))
		case "nobody":
			out = append(out, Nobody())
		default:
			if n, err := strconv.ParseFloat(tok, 64); err == nil {
				out = append(out, Num(n))
			} else if c, ok := colorNames[strings.ToLower(tok)]; ok {
				out = append(out, Num(c))
			} else {
				out = append(out, Str(tok))
			}
		}
	}
	return out
}

// --- .nlogox (NetLogo 7 XML) ---

func parseNLogoX(name, content string) (*FileModel, error) {
	dec := xml.NewDecoder(strings.NewReader(content))
	m := &FileModel{Name: name, View: DefaultView()}
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		se, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		switch se.Name.Local {
		case "code":
			var text string
			if err := dec.DecodeElement(&text, &se); err != nil {
				return nil, err
			}
			m.Code = text
		case "resources":
			if err := m.readResources(dec); err != nil {
				return nil, err
			}
		case "info":
			text, err := readElementText(dec, se.Name.Local)
			if err != nil {
				return nil, err
			}
			m.Info = cleanInfo(text)
		case "model":
			if strings.Contains(attr(se, "version"), "NetLogo 3D") {
				m.Is3D = true
			}
		case "view", "view3d":
			m.View = viewFromXML(se)
			if err := dec.Skip(); err != nil {
				return nil, err
			}
		case "button":
			var text string
			if err := dec.DecodeElement(&text, &se); err != nil {
				return nil, err
			}
			m.Widgets = append(m.Widgets, withXMLDescription(buttonFromXML(se, text), se))
		case "slider":
			m.Widgets = append(m.Widgets, withXMLDescription(sliderFromXML(se), se))
			if err := dec.Skip(); err != nil {
				return nil, err
			}
		case "switch":
			m.Widgets = append(m.Widgets, withXMLDescription(switchFromXML(se), se))
			if err := dec.Skip(); err != nil {
				return nil, err
			}
		case "monitor":
			var text string
			if err := dec.DecodeElement(&text, &se); err != nil {
				return nil, err
			}
			m.Widgets = append(m.Widgets, withXMLDescription(monitorFromXML(se, text), se))
		case "chooser":
			w, err := chooserFromXML(dec, se)
			if err != nil {
				return nil, err
			}
			m.Widgets = append(m.Widgets, withXMLDescription(w, se))
		case "input":
			var text string
			if err := dec.DecodeElement(&text, &se); err != nil {
				return nil, err
			}
			m.Widgets = append(m.Widgets, withXMLDescription(inputFromXML(se, text), se))
		case "note":
			var text string
			if err := dec.DecodeElement(&text, &se); err != nil {
				return nil, err
			}
			m.Widgets = append(m.Widgets, withXMLDescription(Widget{
				Kind: "note", Display: text, FontSize: atoi(attr(se, "fontSize")),
			}, se))
		case "plot":
			w, err := plotFromXML(dec, se)
			if err != nil {
				return nil, err
			}
			m.Widgets = append(m.Widgets, withXMLDescription(w, se))
		case "output":
			m.Widgets = append(m.Widgets, withXMLDescription(outputFromXML(se), se))
			if err := dec.Skip(); err != nil {
				return nil, err
			}
		case "turtleShapes":
			lib, err := readTurtleShapesXML(dec, se)
			if err != nil {
				return nil, err
			}
			if lib.Len() > 0 {
				m.Shapes = lib
			}
		case "systemDynamics":
			sd, err := parseSystemDynamics(dec, se)
			if err != nil {
				return nil, err
			}
			m.Dynamics = sd
		}
	}
	if strings.TrimSpace(m.Code) == "" {
		return nil, fmt.Errorf("model has no code")
	}
	if !m.View.Set {
		m.View = DefaultView()
	}
	return m, nil
}

func viewFromXML(se xml.StartElement) ViewSpec {
	ps := atof(attr(se, "patchSize"))
	if ps <= 0 {
		ps = 13
	}
	v := ViewSpec{
		X: atoi(firstAttr(se, "x", "left")), Y: atoi(firstAttr(se, "y", "top")),
		W: atoi(attr(se, "width")), H: atoi(attr(se, "height")),
		MinPxcor:  atoi(attr(se, "minPxcor")),
		MaxPxcor:  atoi(attr(se, "maxPxcor")),
		MinPycor:  atoi(attr(se, "minPycor")),
		MaxPycor:  atoi(attr(se, "maxPycor")),
		WrapX:     attr(se, "wrappingAllowedX") == "true",
		WrapY:     attr(se, "wrappingAllowedY") == "true",
		PatchSize: ps,
		FontSize:  atoi(attr(se, "fontSize")),
		Set:       true,
	}
	if attr(se, "updateMode") == "1" {
		v.UpdateMode = UpdateOnTicks
	}
	// .nlogox can always store the mode on the view element.
	v.UpdateModeStored = true
	v.TickLabel = attr(se, "tickCounterLabel")
	v.Description = attr(se, "description")
	if se.Name.Local == "view3d" {
		v.Is3D = true
		v.MinPzcor = atoi(attr(se, "minPzcor"))
		v.MaxPzcor = atoi(attr(se, "maxPzcor"))
		v.WrapZ = attr(se, "wrappingAllowedZ") == "true"
		ensure3DViewBox(&v)
	}
	return v
}

// ensure3DViewBox gives a 3D view with no pixel box the size of its
// patch grid. The graphics window's left/top/right/bottom stay as written
// when they are present. A zero box would drop the view off the canvas.
func ensure3DViewBox(v *ViewSpec) {
	if v == nil || !v.Is3D || v.PatchSize <= 0 || (v.W > 0 && v.H > 0) {
		return
	}
	if v.W <= 0 && v.MaxPxcor >= v.MinPxcor {
		v.W = int(float64(v.MaxPxcor-v.MinPxcor+1)*v.PatchSize + 0.5)
	}
	if v.H <= 0 && v.MaxPycor >= v.MinPycor {
		v.H = int(float64(v.MaxPycor-v.MinPycor+1)*v.PatchSize + 0.5)
	}
}

func buttonFromXML(se xml.StartElement, source string) Widget {
	display := attr(se, "display")
	if display == "" {
		display = firstLine(strings.TrimSpace(source))
	}
	kind := strings.ToLower(attr(se, "kind"))
	if kind == "" {
		kind = "observer"
	}
	return Widget{
		Kind:              "button",
		Display:           display,
		Source:            strings.TrimSpace(source),
		Forever:           attr(se, "forever") == "true",
		Agent:             kind,
		DisableUntilTicks: attr(se, "disableUntilTicks") == "true",
	}
}

func sliderFromXML(se xml.StartElement) Widget {
	variable := attr(se, "variable")
	display := attr(se, "display")
	if display == "" {
		display = variable
	}
	step := atof(attr(se, "step"))
	if step == 0 {
		step = 1
	}
	return Widget{
		Kind:     "slider",
		Display:  display,
		Variable: strings.ToLower(variable),
		Min:      atof(attr(se, "min")),
		Max:      atof(attr(se, "max")),
		Value:    atof(attr(se, "default")),
		Step:     step,
		Units:    attr(se, "units"),
	}
}

func switchFromXML(se xml.StartElement) Widget {
	variable := attr(se, "variable")
	display := attr(se, "display")
	if display == "" {
		display = variable
	}
	return Widget{
		Kind:     "switch",
		Display:  display,
		Variable: strings.ToLower(variable),
		On:       attr(se, "on") == "true",
	}
}

func monitorFromXML(se xml.StartElement, source string) Widget {
	display := attr(se, "display")
	source = strings.TrimSpace(source)
	if display == "" {
		display = source
	}
	prec := 17
	if a := attr(se, "precision"); a != "" {
		prec = atoi(a)
	}
	return Widget{Kind: "monitor", Display: display, Source: source, Precision: prec}
}

func chooserFromXML(dec *xml.Decoder, se xml.StartElement) (Widget, error) {
	variable := attr(se, "variable")
	display := attr(se, "display")
	if display == "" {
		display = variable
	}
	cur := atoi(attr(se, "current"))
	var choices []Value
	for {
		tok, err := dec.Token()
		if err != nil {
			return Widget{}, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			if t.Name.Local == "choice" {
				var text string
				if err := dec.DecodeElement(&text, &t); err != nil {
					return Widget{}, err
				}
				choices = append(choices, choiceValue(attr(t, "type"), attr(t, "value"), text))
			} else if err := dec.Skip(); err != nil {
				return Widget{}, err
			}
		case xml.EndElement:
			if t.Name.Local == "chooser" {
				if cur < 0 || cur >= len(choices) {
					cur = 0
				}
				return Widget{
					Kind: "chooser", Display: display, Variable: strings.ToLower(variable),
					Choices: choices, Current: cur,
				}, nil
			}
		}
	}
}

func choiceValue(typ, value, text string) Value {
	switch typ {
	case "double", "number":
		return Num(atof(value))
	case "boolean":
		return Bool(value == "true")
	case "list":
		return Str(strings.TrimSpace(text))
	default:
		if value == "" {
			return Str(text)
		}
		return Str(value)
	}
}

func parsePlotLines(lines []string) Widget {
	x1 := atoi(lineAt(lines, 1))
	y1 := atoi(lineAt(lines, 2))
	x2 := atoi(lineAt(lines, 3))
	y2 := atoi(lineAt(lines, 4))
	w := x2 - x1
	h := y2 - y1
	if w < 0 {
		w = 0
	}
	if h < 0 {
		h = 0
	}
	rest := lines[5:]
	pensAt := -1
	for i, line := range rest {
		if strings.EqualFold(strings.TrimSpace(line), "PENS") {
			pensAt = i
			break
		}
	}
	header := rest
	var penLines []string
	if pensAt >= 0 {
		header = rest[:pensAt]
		penLines = rest[pensAt+1:]
	}
	name := optString(lineAt(header, 0))
	if name == "" {
		name = "plot"
	}
	xMin, xMax := axisSpan(atof(lineAt(header, 3)), atof(lineAt(header, 4)))
	yMin, yMax := axisSpan(atof(lineAt(header, 5)), atof(lineAt(header, 6)))
	auto := true
	if len(header) > 7 && strings.EqualFold(lineAt(header, 7), "false") {
		auto = false
	}
	legend := false
	if len(header) > 8 && strings.EqualFold(lineAt(header, 8), "true") {
		legend = true
	}
	setup, update := "", ""
	if len(header) > 9 {
		setup, update = plotCodePair(lineAt(header, 9))
	}
	pens := make([]PlotPenSpec, 0, len(penLines))
	for _, line := range penLines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		if pen, ok := parsePenLine(line); ok {
			pens = append(pens, pen)
		}
	}
	return Widget{
		Kind: "plot", Display: name,
		X: x1, Y: y1, W: w, H: h,
		XLabel: optString(lineAt(header, 1)), YLabel: optString(lineAt(header, 2)),
		XMin: xMin, XMax: xMax, YMin: yMin, YMax: yMax,
		AutoPlot: auto, Legend: legend,
		PlotSetup: setup, PlotUpdate: update,
		Pens: pens,
	}
}

func plotCodePair(line string) (setup, update string) {
	toks := scanPlotTokens(line)
	if len(toks) > 0 {
		setup = toks[0]
	}
	if len(toks) > 1 {
		update = toks[1]
	}
	return setup, update
}

func parsePenLine(line string) (PlotPenSpec, bool) {
	toks := scanPlotTokens(line)
	if len(toks) == 0 {
		return PlotPenSpec{}, false
	}
	pen := PlotPenSpec{
		Name: toks[0], Interval: 1, Mode: 0, Color: defaultPenColor, InLegend: true,
	}
	if len(toks) > 1 {
		pen.Interval = atof(toks[1])
		if pen.Interval == 0 {
			pen.Interval = 1
		}
	}
	if len(toks) > 2 {
		pen.Mode = atoi(toks[2])
	}
	if len(toks) > 3 {
		pen.Color = int32(atoi(toks[3]))
		if pen.Color == 0 {
			pen.Color = defaultPenColor
		}
	}
	if len(toks) > 4 {
		pen.InLegend = !strings.EqualFold(toks[4], "false")
	}
	if len(toks) > 5 {
		pen.Setup = toks[5]
	}
	if len(toks) > 6 {
		pen.Update = toks[6]
	}
	return pen, true
}

// scanPlotTokens splits a pen line or a "setup" "update" pair. Quoted
// strings keep their contents, including spaces. \" \\ \n \t \r are escapes.
func scanPlotTokens(s string) []string {
	var out []string
	i := 0
	for i < len(s) {
		if s[i] == ' ' || s[i] == '\t' {
			i++
			continue
		}
		if s[i] == '"' {
			var b strings.Builder
			i++
			for i < len(s) {
				if s[i] == '\\' && i+1 < len(s) {
					switch s[i+1] {
					case 'n':
						b.WriteByte('\n')
					case 't':
						b.WriteByte('\t')
					case 'r':
						b.WriteByte('\r')
					default:
						b.WriteByte(s[i+1])
					}
					i += 2
					continue
				}
				if s[i] == '"' {
					i++
					break
				}
				b.WriteByte(s[i])
				i++
			}
			out = append(out, b.String())
			continue
		}
		j := i
		for j < len(s) && s[j] != ' ' && s[j] != '\t' {
			j++
		}
		out = append(out, s[i:j])
		i = j
	}
	return out
}

func plotFromXML(dec *xml.Decoder, se xml.StartElement) (Widget, error) {
	name := firstAttr(se, "display", "name")
	if name == "" {
		name = "plot"
	}
	x := atoi(firstAttr(se, "x", "left"))
	y := atoi(firstAttr(se, "y", "top"))
	w := atoi(firstAttr(se, "width"))
	h := atoi(firstAttr(se, "height"))
	if w == 0 && h == 0 {
		right := atoi(firstAttr(se, "right"))
		bottom := atoi(firstAttr(se, "bottom"))
		if right != 0 || bottom != 0 {
			w = right - x
			h = bottom - y
		}
	}
	if w < 0 {
		w = 0
	}
	if h < 0 {
		h = 0
	}
	xMin, xMax := axisSpan(atof(firstAttr(se, "xMin", "xmin")), atof(firstAttr(se, "xMax", "xmax")))
	yMin, yMax := axisSpan(atof(firstAttr(se, "yMin", "ymin")), atof(firstAttr(se, "yMax", "ymax")))
	auto := true
	if a := firstAttr(se, "autoPlot", "autoPlotOn"); a != "" {
		auto = !strings.EqualFold(a, "false")
	}
	legend := false
	if a := firstAttr(se, "legend", "legendOn"); strings.EqualFold(a, "true") {
		legend = true
	}
	widget := Widget{
		Kind: "plot", Display: name, X: x, Y: y, W: w, H: h,
		XLabel: firstAttr(se, "xLabel", "xlabel", "xAxis"),
		YLabel: firstAttr(se, "yLabel", "ylabel", "yAxis"),
		XMin:   xMin, XMax: xMax, YMin: yMin, YMax: yMax,
		AutoPlot: auto, Legend: legend,
	}
	for {
		tok, err := dec.Token()
		if err != nil {
			return Widget{}, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "setup":
				text, err := xmlText(dec, t)
				if err != nil {
					return Widget{}, err
				}
				widget.PlotSetup = strings.TrimSpace(text)
			case "update":
				text, err := xmlText(dec, t)
				if err != nil {
					return Widget{}, err
				}
				widget.PlotUpdate = strings.TrimSpace(text)
			case "pen":
				pen, err := penFromXML(dec, t)
				if err != nil {
					return Widget{}, err
				}
				widget.Pens = append(widget.Pens, pen)
			default:
				if err := dec.Skip(); err != nil {
					return Widget{}, err
				}
			}
		case xml.EndElement:
			if t.Name.Local == "plot" {
				return widget, nil
			}
		}
	}
}

func penFromXML(dec *xml.Decoder, se xml.StartElement) (PlotPenSpec, error) {
	name := firstAttr(se, "name", "display")
	if name == "" {
		name = "default"
	}
	interval := atof(attr(se, "interval"))
	if interval == 0 {
		interval = 1
	}
	color := int32(atoi(attr(se, "color")))
	if attr(se, "color") == "" || color == 0 {
		color = defaultPenColor
	}
	pen := PlotPenSpec{
		Name: name, Interval: interval, Mode: atoi(attr(se, "mode")), Color: color,
		InLegend: !strings.EqualFold(firstAttr(se, "legend", "inLegend"), "false"),
		Setup:    attr(se, "setup"), Update: attr(se, "update"),
	}
	for {
		tok, err := dec.Token()
		if err != nil {
			return PlotPenSpec{}, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			text, err := xmlText(dec, t)
			if err != nil {
				return PlotPenSpec{}, err
			}
			switch t.Name.Local {
			case "setup":
				pen.Setup = strings.TrimSpace(text)
			case "update":
				pen.Update = strings.TrimSpace(text)
			}
		case xml.EndElement:
			if t.Name.Local == "pen" {
				return pen, nil
			}
		}
	}
}

func xmlText(dec *xml.Decoder, se xml.StartElement) (string, error) {
	var text string
	if err := dec.DecodeElement(&text, &se); err != nil {
		return "", err
	}
	return text, nil
}

func firstAttr(se xml.StartElement, names ...string) string {
	for _, name := range names {
		if v := attr(se, name); v != "" {
			return v
		}
	}
	return ""
}

// PlotSpecs is the runtime plot list for these widgets.
func PlotSpecs(widgets []Widget) []PlotSpec {
	var out []PlotSpec
	for _, w := range widgets {
		if w.Kind != "plot" {
			continue
		}
		out = append(out, PlotSpec{
			Name: w.Display, XLabel: w.XLabel, YLabel: w.YLabel,
			XMin: w.XMin, XMax: w.XMax, YMin: w.YMin, YMax: w.YMax,
			AutoPlot: w.AutoPlot, Legend: w.Legend,
			Setup: w.PlotSetup, Update: w.PlotUpdate,
			Pens: append([]PlotPenSpec(nil), w.Pens...),
		})
	}
	return out
}

func parseOutputLines(lines []string) Widget {
	// NetLogo writes left, top, right, bottom, then the font size.
	x1 := atoi(lineAt(lines, 1))
	y1 := atoi(lineAt(lines, 2))
	x2 := atoi(lineAt(lines, 3))
	y2 := atoi(lineAt(lines, 4))
	w := x2 - x1
	h := y2 - y1
	if w < 0 {
		w = 0
	}
	if h < 0 {
		h = 0
	}
	fs := atoi(lineAt(lines, 5))
	if fs <= 0 {
		fs = 12
	}
	return Widget{Kind: "output", Display: "Output", X: x1, Y: y1, W: w, H: h, FontSize: fs}
}

func outputFromXML(se xml.StartElement) Widget {
	fs := atoi(attr(se, "fontSize"))
	if fs <= 0 {
		fs = 12
	}
	w := atoi(attr(se, "width"))
	h := atoi(attr(se, "height"))
	if w < 0 {
		w = 0
	}
	if h < 0 {
		h = 0
	}
	return Widget{
		Kind: "output", Display: "Output",
		X: atoi(attr(se, "x")), Y: atoi(attr(se, "y")),
		W: w, H: h, FontSize: fs,
	}
}

func inputFromXML(se xml.StartElement, text string) Widget {
	variable := attr(se, "variable")
	typ := attr(se, "type")
	w := Widget{Kind: "input", Display: variable, Variable: strings.ToLower(variable), Text: text, InputType: typ}
	if typ == "number" || typ == "color" {
		w.Value = atof(text)
	}
	return w
}

func attr(se xml.StartElement, name string) string {
	for _, a := range se.Attr {
		if a.Name.Local == name {
			return a.Value
		}
	}
	return ""
}

// readElementText reads until the matching end tag. Character data,
// including a CDATA section, is kept as written so Markdown such as
// <sub> survives. Nested elements contribute their text only.
func readElementText(dec *xml.Decoder, end string) (string, error) {
	var b strings.Builder
	for {
		tok, err := dec.Token()
		if err != nil {
			return "", err
		}
		switch t := tok.(type) {
		case xml.CharData:
			b.Write(t)
		case xml.StartElement:
			inner, err := readElementText(dec, t.Name.Local)
			if err != nil {
				return "", err
			}
			b.WriteString(inner)
		case xml.EndElement:
			if t.Name.Local == end {
				return b.String(), nil
			}
		}
	}
}

func cleanInfo(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	return strings.TrimSpace(s)
}

// --- compile and apply ---

// Compile parses the code and marks widget variables as interface globals,
// so clear-all leaves sliders and switches alone.
func (m *FileModel) Compile() (*Program, error) {
	code := m.Code
	if strings.Contains(code, "__includes") {
		dir := ""
		if m.Path != "" {
			dir = filepath.Dir(m.Path)
		}
		expanded, err := expandIncludes(code, dir, map[string]bool{})
		if err != nil {
			return nil, err
		}
		code = expanded
	}
	parse := Parse
	if m.Is3D {
		parse = Parse3D
	}
	if extra := m.Dynamics.Source(); extra != "" {
		if !strings.HasSuffix(code, "\n") {
			code += "\n"
		}
		code += extra
	}
	prog, err := parse(code)
	if err != nil {
		return nil, err
	}
	if prog.InterfaceVars == nil {
		prog.InterfaceVars = map[string]bool{}
	}
	for _, w := range m.Widgets {
		if w.Variable != "" {
			prog.InterfaceVars[w.Variable] = true
		}
	}
	return prog, nil
}

// NewVM builds a world from the view and installs widget values.
// seed 0 keeps the clock-seeded RNG from NewWorld.
func (m *FileModel) NewVM(seed int64) (*VM, error) {
	prog, err := m.Compile()
	if err != nil {
		return nil, err
	}
	v := m.View
	if !v.Set {
		v = DefaultView()
	}
	if v.MaxPxcor < v.MinPxcor || v.MaxPycor < v.MinPycor {
		return nil, fmt.Errorf("the world is empty")
	}
	var w *World
	if m.Is3D {
		if err := ValidWorld3D(v.MinPxcor, v.MaxPxcor, v.MinPycor, v.MaxPycor, v.MinPzcor, v.MaxPzcor); err != nil {
			return nil, err
		}
		w = NewWorld3D(v.MinPxcor, v.MaxPxcor, v.MinPycor, v.MaxPycor, v.MinPzcor, v.MaxPzcor)
	} else {
		w = NewWorld(v.MinPxcor, v.MaxPxcor, v.MinPycor, v.MaxPycor, v.WrapX, v.WrapY)
	}
	if v.PatchSize > 0 {
		w.PatchSize = v.PatchSize
	}
	if v.FontSize > 0 {
		w.LabelFont = v.FontSize
	}
	if m.Shapes != nil && m.Shapes.Len() > 0 {
		w.Shapes = m.Shapes
	}
	if seed != 0 {
		w.Seed(seed)
	}
	vm := NewVM(prog, w)
	vm.UpdatesOnTicks = v.UpdateMode == UpdateOnTicks
	if m.Path != "" {
		vm.ModelDir = filepath.Dir(m.Path)
	}
	m.Apply(vm)
	vm.setResources(m.Resources)
	return vm, nil
}

// Apply copies slider, switch, chooser, and input values into globals,
// and installs plot widgets on the VM.
func (m *FileModel) Apply(vm *VM) {
	vm.SetHasOutput(m.HasOutput())
	vm.InstallPlots(PlotSpecs(m.Widgets))
	for i := range m.Widgets {
		w := &m.Widgets[i]
		if w.Variable == "" {
			continue
		}
		switch w.Kind {
		case "slider":
			vm.World.SetGlobal(w.Variable, Num(w.Value))
		case "switch":
			vm.World.SetGlobal(w.Variable, Bool(w.On))
		case "chooser":
			if w.Current >= 0 && w.Current < len(w.Choices) {
				vm.World.SetGlobal(w.Variable, w.Choices[w.Current])
			}
		case "input":
			if strings.EqualFold(w.InputType, "number") || strings.EqualFold(w.InputType, "color") || w.InputType == "Number" || w.InputType == "Color" {
				vm.World.SetGlobal(w.Variable, Num(w.Value))
			} else if w.Text != "" {
				vm.World.SetGlobal(w.Variable, Str(w.Text))
			}
		}
	}
}

// HasOutput reports whether the model defines an output widget.
func (m *FileModel) HasOutput() bool {
	for i := range m.Widgets {
		if m.Widgets[i].Kind == "output" {
			return true
		}
	}
	return false
}

// ButtonByName finds a button whose display or source equals name.
func (m *FileModel) ButtonByName(name string) *Widget {
	name = strings.ToLower(name)
	for i := range m.Widgets {
		w := &m.Widgets[i]
		if w.Kind != "button" {
			continue
		}
		if strings.ToLower(w.Display) == name || strings.ToLower(strings.TrimSpace(w.Source)) == name {
			return w
		}
	}
	return nil
}

func lineAt(lines []string, i int) string {
	if i < 0 || i >= len(lines) {
		return ""
	}
	return strings.TrimSpace(lines[i])
}

// widgetDescriptionPrefix is an extra line GoNetLogo appends to a classic
// widget block. NetLogo's own fields stay on their numbered lines, and a
// file that has no such line loads with an empty description.
const widgetDescriptionPrefix = "# gonetlogo-description:"

func finishWidget(w Widget, lines []string) Widget {
	w.Description = widgetDescription(lines)
	return w
}

func widgetDescription(lines []string) string {
	for _, line := range lines {
		trim := strings.TrimSpace(line)
		if strings.HasPrefix(trim, widgetDescriptionPrefix) {
			return strings.TrimSpace(strings.TrimPrefix(trim, widgetDescriptionPrefix))
		}
	}
	return ""
}

func withXMLDescription(w Widget, se xml.StartElement) Widget {
	w.Description = attr(se, "description")
	return applyXMLBox(w, se)
}

// applyXMLBox copies x, y, width, and height when the element has them.
// A widget the parser already sized, and an element with none of these
// attributes, keeps the box it has.
func applyXMLBox(w Widget, se xml.StartElement) Widget {
	has := false
	for _, name := range []string{"x", "y", "width", "height", "left", "top", "right", "bottom"} {
		if attr(se, name) != "" {
			has = true
			break
		}
	}
	if !has {
		return w
	}
	x := atoi(firstAttr(se, "x", "left"))
	y := atoi(firstAttr(se, "y", "top"))
	width := atoi(attr(se, "width"))
	height := atoi(attr(se, "height"))
	if width == 0 && height == 0 {
		right := atoi(attr(se, "right"))
		bottom := atoi(attr(se, "bottom"))
		if right != 0 || bottom != 0 {
			width = right - x
			height = bottom - y
		}
	}
	if width < 0 {
		width = 0
	}
	if height < 0 {
		height = 0
	}
	w.X, w.Y, w.W, w.H = x, y, width, height
	return w
}

// boxFromLines reads the left, top, right, and bottom lines every classic
// widget and the graphics window share.
func tickLabelFromLines(lines []string) string {
	s := lineAt(lines, 24)
	if s == "" || s == "NIL" {
		return ""
	}
	return s
}

func boxFromLines(lines []string) (x, y, w, h int) {
	x = atoi(lineAt(lines, 1))
	y = atoi(lineAt(lines, 2))
	w = atoi(lineAt(lines, 3)) - x
	h = atoi(lineAt(lines, 4)) - y
	if w < 0 {
		w = 0
	}
	if h < 0 {
		h = 0
	}
	return
}

func optString(s string) string {
	if s == "NIL" {
		return ""
	}
	return s
}

func optUnescape(s string) string {
	s = optString(s)
	if s == "" {
		return ""
	}
	return unescapeLogo(s)
}

func unescapeLogo(s string) string {
	if !strings.Contains(s, `\`) {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] != '\\' || i+1 >= len(s) {
			b.WriteByte(s[i])
			continue
		}
		switch s[i+1] {
		case 'n':
			b.WriteByte('\n')
		case 't':
			b.WriteByte('\t')
		case 'r':
			b.WriteByte('\r')
		case '\\', '"':
			b.WriteByte(s[i+1])
		default:
			b.WriteByte(s[i+1])
		}
		i++
	}
	return b.String()
}

func firstLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return strings.TrimSpace(s[:i])
	}
	return s
}

func atoi(s string) int {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		f, err2 := strconv.ParseFloat(s, 64)
		if err2 != nil {
			return 0
		}
		return int(f)
	}
	return n
}

func atof(s string) float64 {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}
	n, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0
	}
	return n
}

// ErrUpdateModeNotStored means this file has no view-update field to rewrite.
// Classic 3D files keep min-pzcor on the line a 2D file uses for the mode.
var ErrUpdateModeNotStored = errors.New("view update mode is not stored in this file")

// ParseUpdateMode accepts the web control's values and the file's 0 or 1.
func ParseUpdateMode(s string) (int, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "0", "continuous":
		return UpdateContinuous, nil
	case "1", "ticks", "on ticks", "on-ticks":
		return UpdateOnTicks, nil
	default:
		return 0, fmt.Errorf("view updates must be \"ticks\" or \"continuous\"")
	}
}

// UpdateModeName is the value the web UI sends and stores. "ticks" is
// NetLogo's on ticks. Anything else is continuous.
func UpdateModeName(mode int) string {
	if mode == UpdateOnTicks {
		return "ticks"
	}
	return "continuous"
}

// RewriteUpdateMode sets the view update mode in a model file's text.
// A classic 2D file stores it on graphics-window line 21. A .nlogox file
// stores it in the view element's updateMode attribute. The rest of the
// file is left as it was, so a later save keeps the choice.
func RewriteUpdateMode(source string, mode int) (string, error) {
	if mode != UpdateContinuous && mode != UpdateOnTicks {
		return source, fmt.Errorf("view update mode must be 0 or 1")
	}
	if ModelTextIsXML(source) {
		return rewriteXMLUpdateMode(source, mode)
	}
	return rewriteClassicUpdateMode(source, mode)
}

// ModelTextIsXML reports whether the file text is a .nlogox document.
func ModelTextIsXML(source string) bool {
	trim := strings.TrimSpace(source)
	return strings.HasPrefix(trim, "<?xml") || strings.HasPrefix(trim, "<model") || strings.Contains(trim, "<view")
}

var updateModeAttr = regexp.MustCompile(`updateMode="[01]"`)
var viewOpenTag = regexp.MustCompile(`<view(?:3d)?\b[^>]*?>`)

func rewriteXMLUpdateMode(source string, mode int) (string, error) {
	attr := fmt.Sprintf(`updateMode="%d"`, mode)
	if updateModeAttr.MatchString(source) {
		return updateModeAttr.ReplaceAllString(source, attr), nil
	}
	loc := viewOpenTag.FindStringIndex(source)
	if loc == nil {
		return source, ErrUpdateModeNotStored
	}
	tag := source[loc[0]:loc[1]]
	if strings.HasSuffix(tag, "/>") {
		tag = strings.TrimSuffix(tag, "/>") + " " + attr + "/>"
	} else {
		tag = strings.TrimSuffix(tag, ">") + " " + attr + ">"
	}
	return source[:loc[0]] + tag + source[loc[1]:], nil
}

func rewriteClassicUpdateMode(source string, mode int) (string, error) {
	nl := "\n"
	if strings.Contains(source, "\r\n") {
		nl = "\r\n"
	}
	norm := strings.ReplaceAll(source, "\r\n", "\n")
	parts := strings.Split(norm, sectionSep)
	if len(parts) < 2 {
		return source, fmt.Errorf("model has no widget section")
	}
	if len(parts) > 4 && strings.Contains(parts[4], "NetLogo 3D") {
		return source, ErrUpdateModeNotStored
	}
	lines := strings.Split(parts[1], "\n")
	i := 0
	for i < len(lines) {
		if strings.TrimSpace(lines[i]) == "" {
			i++
			continue
		}
		start := i
		for i < len(lines) && strings.TrimSpace(lines[i]) != "" {
			i++
		}
		if !strings.EqualFold(strings.TrimSpace(lines[start]), "GRAPHICS-WINDOW") {
			continue
		}
		if start+21 >= i {
			return source, fmt.Errorf("graphics window has no update-mode line")
		}
		lines[start+21] = strconv.Itoa(mode)
		parts[1] = strings.Join(lines, "\n")
		out := strings.Join(parts, sectionSep)
		if nl == "\r\n" {
			out = strings.ReplaceAll(out, "\n", "\r\n")
		}
		return out, nil
	}
	return source, fmt.Errorf("model has no graphics window")
}
