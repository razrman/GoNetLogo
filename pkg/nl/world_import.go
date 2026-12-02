package nl

import (
	"fmt"
	"image/color"
	"math"
	"os"
	"strings"

	"gonetlogo/pkg/nl/ext/bitmap"
)

// importWorld reads an export-world document, the text resource:get
// returns for a csv world. The caller already holds the world lock.
func (vm *VM) importWorld(text string) error {
	if vm == nil || vm.World == nil {
		return fmt.Errorf("import-a:world found no world")
	}
	sections := worldSections(text)
	if len(sections) == 0 {
		return fmt.Errorf("import-a:world: the text is not an export-world file")
	}
	w := vm.World
	var globalHeader, globalVals []string
	if rows := sections["GLOBALS"]; len(rows) >= 2 {
		globalHeader = parseCSV(rows[0])
		globalVals = parseCSV(rows[1])
		minX, maxX := w.MinPxcor, w.MaxPxcor
		minY, maxY := w.MinPycor, w.MaxPycor
		for i, name := range globalHeader {
			if i >= len(globalVals) {
				break
			}
			n, ok := literalInt(w, globalVals[i])
			if !ok {
				continue
			}
			switch name {
			case "min-pxcor":
				minX = n
			case "max-pxcor":
				maxX = n
			case "min-pycor":
				minY = n
			case "max-pycor":
				maxY = n
			}
		}
		if minX != w.MinPxcor || maxX != w.MaxPxcor || minY != w.MinPycor || maxY != w.MaxPycor {
			w.Resize(minX, maxX, minY, maxY, w.WrapX, w.WrapY)
		}
	}
	w.ClearTurtles()
	w.ClearDrawing()
	// Turtles are created before their variables are read, and globals
	// are applied last, so {turtle N} can point at an imported turtle.
	type importedTurtle struct {
		t      *Turtle
		fields []string
	}
	var turtles []importedTurtle
	var turtleHeader []string
	var turtleCols map[string]int
	if rows := sections["TURTLES"]; len(rows) >= 2 {
		turtleHeader = parseCSV(rows[0])
		turtleCols = indexCols(turtleHeader)
		for _, row := range rows[1:] {
			if strings.TrimSpace(row) == "" {
				continue
			}
			fields := parseCSV(row)
			who, ok := literalInt(w, field(fields, turtleCols, "who"))
			if !ok {
				continue
			}
			x, _ := literalNumber(w, field(fields, turtleCols, "xcor"))
			y, _ := literalNumber(w, field(fields, turtleCols, "ycor"))
			heading, _ := literalNumber(w, field(fields, turtleCols, "heading"))
			breed, err := importBreed(w, field(fields, turtleCols, "breed"))
			if err != nil {
				return err
			}
			t := w.CreateTurtle(breed, x, y, 0, int(heading))
			adoptWho(w, t, who)
			turtles = append(turtles, importedTurtle{t: t, fields: fields})
		}
	}
	for _, row := range turtles {
		if err := applyTurtleImport(w, row.t, turtleHeader, turtleCols, row.fields); err != nil {
			return err
		}
	}
	if rows := sections["PATCHES"]; len(rows) >= 2 {
		header := parseCSV(rows[0])
		col := indexCols(header)
		for _, row := range rows[1:] {
			fields := parseCSV(row)
			px, ok1 := literalInt(w, field(fields, col, "pxcor"))
			py, ok2 := literalInt(w, field(fields, col, "pycor"))
			if !ok1 || !ok2 {
				continue
			}
			p := w.GetPatch(px, py)
			if p == nil {
				continue
			}
			if err := applyPatchImport(w, p, header, col, fields); err != nil {
				return err
			}
		}
	}
	for i, name := range globalHeader {
		if i >= len(globalVals) {
			break
		}
		if _, ok := w.globals[name]; !ok {
			continue
		}
		v, err := readLogoLiteral(w, globalVals[i])
		if err != nil {
			return err
		}
		w.globals[name] = v
	}
	return nil
}

func (vm *VM) importWorldFile(v Value) error {
	if v.K != KindString {
		return fmt.Errorf("import-world expected a file name, got %s", v.TypeName())
	}
	path := v.S
	b, err := os.ReadFile(vm.resolvePath(path))
	if err != nil {
		return fmt.Errorf("import-world: cannot read %q", path)
	}
	return vm.importWorld(string(b))
}

func (vm *VM) importImageFile(v Value, netLogo, asDrawing bool) error {
	name := "import-pcolors"
	if asDrawing {
		name = "import-drawing"
	} else if !netLogo {
		name = "import-pcolors-rgb"
	}
	if v.K != KindString {
		return fmt.Errorf("%s expected a file name, got %s", name, v.TypeName())
	}
	path := v.S
	b, err := os.ReadFile(vm.resolvePath(path))
	if err != nil {
		return fmt.Errorf("%s: cannot read %q", name, path)
	}
	im, err := bitmap.Decode(b)
	if err != nil {
		return fmt.Errorf("%s: cannot decode %q", name, path)
	}
	if asDrawing {
		return vm.paintDrawing(im)
	}
	return vm.paintPatches(im, netLogo)
}

func (vm *VM) paintPatches(im *bitmap.Image, netLogo bool) error {
	w := vm.World
	pw := w.MaxPxcor - w.MinPxcor + 1
	ph := w.MaxPycor - w.MinPycor + 1
	scaled, err := im.Scaled(pw, ph)
	if err != nil {
		return err
	}
	for py := w.MaxPycor; py >= w.MinPycor; py-- {
		for px := w.MinPxcor; px <= w.MaxPxcor; px++ {
			r, g, b, a := scaled.At(px-w.MinPxcor, w.MaxPycor-py)
			if a == 0 {
				continue
			}
			p := w.GetPatch(px, py)
			if p == nil {
				continue
			}
			if netLogo {
				p.PColor = ApproximateRGB(int(r), int(g), int(b))
				p.HasRGB = false
				continue
			}
			p.RGB = color.RGBA{R: r, G: g, B: b, A: 255}
			p.HasRGB = true
		}
	}
	return nil
}

func (vm *VM) paintDrawing(im *bitmap.Image) error {
	w := vm.World
	ps := w.PatchSize
	if ps < 1 {
		ps = 1
	}
	width := int(math.Round(float64(w.MaxPxcor-w.MinPxcor+1) * ps))
	height := int(math.Round(float64(w.MaxPycor-w.MinPycor+1) * ps))
	scaled, err := im.Scaled(width, height)
	if err != nil {
		return err
	}
	return w.blitInk(scaled.W, scaled.H, scaled.Pix, 0, 0)
}

func adoptWho(w *World, t *Turtle, who int) {
	if t == nil || t.Who == who {
		if t != nil && who+1 > w.nextWho {
			w.nextWho = who + 1
		}
		return
	}
	delete(w.turtles, t.Who)
	for i, id := range w.whoSeq {
		if id == t.Who {
			w.whoSeq[i] = who
			break
		}
	}
	t.Who = who
	w.turtles[who] = t
	if who+1 > w.nextWho {
		w.nextWho = who + 1
	}
}

func importBreed(w *World, raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "{all-turtles}" {
		return "turtles", nil
	}
	v, err := readLogoLiteral(w, raw)
	if err != nil {
		return "", err
	}
	if v.K == KindAgentset && v.Set != nil {
		if v.Set.Kind == KindTurtle && v.Set.All {
			return "turtles", nil
		}
		if v.Set.Breed != "" {
			return v.Set.Breed, nil
		}
	}
	if v.K == KindString && v.S != "" {
		return v.S, nil
	}
	return "", fmt.Errorf("import-a:world: expected a breed, got %s", raw)
}

func applyTurtleImport(w *World, t *Turtle, header []string, col map[string]int, fields []string) error {
	if v, ok, err := fieldLiteral(w, fields, col, "color"); err != nil {
		return err
	} else if ok {
		if err := applyImportColor(&t.Color, &t.RGB, &t.HasRGB, v); err != nil {
			return err
		}
	}
	if v, ok, err := fieldLiteral(w, fields, col, "heading"); err != nil {
		return err
	} else if ok && v.K == KindNum {
		t.Heading = v.N
		w.normalizeHeading(t)
	}
	if v, ok, err := fieldLiteral(w, fields, col, "shape"); err != nil {
		return err
	} else if ok && v.K == KindString && v.S != "" {
		t.Shape = v.S
	}
	if v, ok, err := fieldLiteral(w, fields, col, "label"); err != nil {
		return err
	} else if ok {
		t.Label = v
	}
	if v, ok, err := fieldLiteral(w, fields, col, "hidden?"); err != nil {
		return err
	} else if ok && v.K == KindBool {
		t.Hidden = v.B
	}
	if v, ok, err := fieldLiteral(w, fields, col, "size"); err != nil {
		return err
	} else if ok && v.K == KindNum && v.N > 0 {
		t.Size = v.N
	}
	if v, ok, err := fieldLiteral(w, fields, col, "pen-size"); err != nil {
		return err
	} else if ok && v.K == KindNum {
		t.PenSize = v.N
	}
	if v, ok, err := fieldLiteral(w, fields, col, "pen-mode"); err != nil {
		return err
	} else if ok && v.K == KindString {
		switch strings.ToLower(v.S) {
		case "up":
			t.PenDown, t.PenErase = false, false
		case "down":
			t.PenDown, t.PenErase = true, false
		case "erase":
			t.PenDown, t.PenErase = false, true
		}
	}
	if v, ok, err := fieldLiteral(w, fields, col, "label-color"); err != nil {
		return err
	} else if ok {
		if t.Vars == nil {
			t.Vars = map[string]Value{}
		}
		t.Vars["label-color"] = v
	}
	for _, name := range header {
		switch name {
		case "who", "color", "heading", "xcor", "ycor", "shape", "label", "label-color",
			"breed", "hidden?", "size", "pen-size", "pen-mode":
			continue
		}
		v, ok, err := fieldLiteral(w, fields, col, name)
		if err != nil {
			return err
		}
		if !ok {
			continue
		}
		if t.Vars == nil {
			t.Vars = map[string]Value{}
		}
		t.Vars[name] = v
	}
	return nil
}

func applyPatchImport(w *World, p *Patch, header []string, col map[string]int, fields []string) error {
	if v, ok, err := fieldLiteral(w, fields, col, "pcolor"); err != nil {
		return err
	} else if ok {
		if err := applyImportColor(&p.PColor, &p.RGB, &p.HasRGB, v); err != nil {
			return err
		}
	}
	if v, ok, err := fieldLiteral(w, fields, col, "plabel"); err != nil {
		return err
	} else if ok {
		p.Label = v
	}
	if v, ok, err := fieldLiteral(w, fields, col, "plabel-color"); err != nil {
		return err
	} else if ok {
		if p.Vars == nil {
			p.Vars = map[string]Value{}
		}
		p.Vars["plabel-color"] = v
	}
	for _, name := range header {
		switch name {
		case "pxcor", "pycor", "pcolor", "plabel", "plabel-color":
			continue
		}
		v, ok, err := fieldLiteral(w, fields, col, name)
		if err != nil {
			return err
		}
		if !ok {
			continue
		}
		if p.Vars == nil {
			p.Vars = map[string]Value{}
		}
		p.Vars[name] = v
	}
	return nil
}

func applyImportColor(n *float64, rgb *color.RGBA, has *bool, v Value) error {
	switch v.K {
	case KindNum:
		*n = v.N
		*has = false
		return nil
	case KindList:
		c, _, err := ColorFromValue(v)
		if err != nil {
			return fmt.Errorf("import-a:world: %s", err.Error())
		}
		*rgb = c
		*has = true
		return nil
	default:
		return fmt.Errorf("import-a:world: expected a color, got %s", v.TypeName())
	}
}

func fieldLiteral(w *World, fields []string, col map[string]int, name string) (Value, bool, error) {
	raw := strings.TrimSpace(field(fields, col, name))
	if raw == "" {
		return Value{}, false, nil
	}
	v, err := readLogoLiteral(w, raw)
	if err != nil {
		return Value{}, false, err
	}
	return v, true, nil
}

func worldSections(text string) map[string][]string {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	out := map[string][]string{}
	for i := 0; i < len(lines); i++ {
		trim := strings.TrimSpace(lines[i])
		name, ok := sectionTitle(trim)
		if !ok {
			continue
		}
		i++
		var block []string
		for i < len(lines) {
			row := strings.TrimSpace(lines[i])
			if row == "" {
				break
			}
			if _, next := sectionTitle(row); next {
				i--
				break
			}
			block = append(block, lines[i])
			i++
		}
		out[name] = block
	}
	return out
}

func sectionTitle(line string) (string, bool) {
	if len(line) < 3 || line[0] != '"' || line[len(line)-1] != '"' || strings.Contains(line, ",") {
		return "", false
	}
	name := line[1 : len(line)-1]
	if name == "" || name != strings.ToUpper(name) {
		return "", false
	}
	return name, true
}

func indexCols(header []string) map[string]int {
	col := map[string]int{}
	for i, name := range header {
		col[name] = i
	}
	return col
}

func field(fields []string, col map[string]int, name string) string {
	i, ok := col[name]
	if !ok || i >= len(fields) {
		return ""
	}
	return fields[i]
}

func parseCSV(line string) []string {
	var out []string
	var b strings.Builder
	inQuote := false
	for i := 0; i < len(line); i++ {
		c := line[i]
		if inQuote {
			if c == '"' {
				if i+1 < len(line) && line[i+1] == '"' {
					b.WriteByte('"')
					i++
					continue
				}
				inQuote = false
				continue
			}
			b.WriteByte(c)
			continue
		}
		switch c {
		case '"':
			inQuote = true
		case ',':
			out = append(out, b.String())
			b.Reset()
		default:
			b.WriteByte(c)
		}
	}
	out = append(out, b.String())
	return out
}

// readLogoLiteral parses one export-world cell after CSV decoding.
// The text is a NetLogo literal: a string, number, boolean, list, nobody,
// or an agent reference such as {turtle 3}. A blank cell is an empty string.
func readLogoLiteral(w *World, s string) (Value, error) {
	if strings.TrimSpace(s) == "" {
		return Str(""), nil
	}
	r := &litReader{w: w, toks: Lex(s)}
	v, err := r.value()
	if err != nil {
		return Value{}, fmt.Errorf("import-a:world: %w", err)
	}
	if r.peek().Kind != TokEOF {
		return Value{}, fmt.Errorf("import-a:world: extra text in %q", s)
	}
	return v, nil
}

func literalNumber(w *World, s string) (float64, bool) {
	v, err := readLogoLiteral(w, s)
	if err != nil || v.K != KindNum || math.IsNaN(v.N) || math.IsInf(v.N, 0) {
		return 0, false
	}
	return v.N, true
}

func literalInt(w *World, s string) (int, bool) {
	n, ok := literalNumber(w, s)
	if !ok {
		return 0, false
	}
	return int(math.Round(n)), true
}

type litReader struct {
	w    *World
	toks []Token
	i    int
}

func (r *litReader) peek() Token {
	if r.i >= len(r.toks) {
		return Token{Kind: TokEOF}
	}
	return r.toks[r.i]
}

func (r *litReader) next() Token {
	t := r.peek()
	if t.Kind != TokEOF {
		r.i++
	}
	return t
}

func (r *litReader) value() (Value, error) {
	t := r.peek()
	switch t.Kind {
	case TokError:
		return Value{}, fmt.Errorf("%s", t.Lit)
	case TokNumber:
		r.next()
		return Num(t.Num), nil
	case TokString:
		r.next()
		return Str(t.Lit), nil
	case TokLBrack:
		return r.list()
	case TokLBrace:
		return r.agentRef()
	case TokIdent:
		r.next()
		switch t.Lit {
		case "true":
			return Bool(true), nil
		case "false":
			return Bool(false), nil
		case "nobody":
			return Nobody(), nil
		case "pi":
			return Num(math.Pi), nil
		case "e":
			return Num(math.E), nil
		default:
			if c, ok := colorNames[t.Lit]; ok {
				return Num(c), nil
			}
			return Value{}, fmt.Errorf("expected a literal value, got %s", t.Text)
		}
	default:
		return Value{}, fmt.Errorf("expected a literal value, got %s", t.String())
	}
}

func (r *litReader) list() (Value, error) {
	r.next()
	var xs []Value
	for {
		t := r.peek()
		if t.Kind == TokRBrack {
			r.next()
			if xs == nil {
				xs = []Value{}
			}
			return List(xs...), nil
		}
		if t.Kind == TokEOF {
			return Value{}, fmt.Errorf("expected ]")
		}
		v, err := r.value()
		if err != nil {
			return Value{}, err
		}
		xs = append(xs, v)
	}
}

func (r *litReader) agentRef() (Value, error) {
	r.next()
	var words []string
	var nums []float64
	for {
		t := r.peek()
		switch t.Kind {
		case TokRBrace:
			r.next()
			return r.resolveAgent(words, nums)
		case TokEOF:
			return Value{}, fmt.Errorf("expected }")
		case TokIdent:
			words = append(words, t.Lit)
			r.next()
		case TokNumber:
			nums = append(nums, t.Num)
			r.next()
		default:
			return Value{}, fmt.Errorf("expected an agent reference")
		}
	}
}

func (r *litReader) resolveAgent(words []string, nums []float64) (Value, error) {
	if len(words) == 0 {
		return Value{}, fmt.Errorf("expected an agent reference")
	}
	w := r.w
	switch words[0] {
	case "turtle":
		if len(words) != 1 || len(nums) != 1 {
			return Value{}, fmt.Errorf("expected {turtle WHO}")
		}
		t := w.Turtle(int(math.Round(nums[0])))
		if t == nil {
			return Nobody(), nil
		}
		return AgentVal(t), nil
	case "patch":
		if len(words) != 1 || len(nums) != 2 {
			return Value{}, fmt.Errorf("expected {patch PXCOR PYCOR}")
		}
		p := w.GetPatch(int(math.Round(nums[0])), int(math.Round(nums[1])))
		if p == nil {
			return Nobody(), nil
		}
		return AgentVal(p), nil
	case "link":
		if len(words) != 1 || len(nums) != 2 {
			return Value{}, fmt.Errorf("expected {link END1 END2}")
		}
		a := w.Turtle(int(math.Round(nums[0])))
		b := w.Turtle(int(math.Round(nums[1])))
		if a == nil || b == nil {
			return Nobody(), nil
		}
		if l := w.findLink(a, b, true); l != nil {
			return AgentVal(l), nil
		}
		if l := w.findLink(a, b, false); l != nil {
			return AgentVal(l), nil
		}
		return Nobody(), nil
	case "breed":
		if len(words) != 2 || len(nums) != 0 {
			return Value{}, fmt.Errorf("expected {breed NAME}")
		}
		return breedAgentset(w, words[1])
	case "all-turtles":
		if len(words) != 1 || len(nums) != 0 {
			return Value{}, fmt.Errorf("expected {all-turtles}")
		}
		return SetVal(w.Turtles()), nil
	case "all-patches":
		if len(words) != 1 || len(nums) != 0 {
			return Value{}, fmt.Errorf("expected {all-patches}")
		}
		return SetVal(w.Patches()), nil
	case "all-links":
		if len(words) != 1 || len(nums) != 0 {
			return Value{}, fmt.Errorf("expected {all-links}")
		}
		return SetVal(w.Links()), nil
	default:
		return Value{}, fmt.Errorf("unknown agent reference {%s}", strings.Join(words, " "))
	}
}

func breedAgentset(w *World, name string) (Value, error) {
	switch name {
	case "turtles":
		return SetVal(w.Turtles()), nil
	case "patches":
		return SetVal(w.Patches()), nil
	case "links":
		return SetVal(w.Links()), nil
	}
	if _, ok := w.Breed(name); ok {
		return SetVal(w.TurtlesOfBreed(name)), nil
	}
	if _, ok := w.LinkBreed(name); ok {
		return SetVal(&AgentSet{Kind: KindLink, Breed: name, Named: true}), nil
	}
	return Value{}, fmt.Errorf("unknown breed %s", name)
}
