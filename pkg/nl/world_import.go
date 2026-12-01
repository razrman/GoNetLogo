package nl

import (
	"fmt"
	"image/color"
	"math"
	"os"
	"strconv"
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
	if rows := sections["GLOBALS"]; len(rows) >= 2 {
		header := parseCSV(rows[0])
		vals := parseCSV(rows[1])
		minX, maxX := w.MinPxcor, w.MaxPxcor
		minY, maxY := w.MinPycor, w.MaxPycor
		for i, name := range header {
			if i >= len(vals) {
				break
			}
			switch name {
			case "min-pxcor":
				if n, err := strconv.Atoi(vals[i]); err == nil {
					minX = n
				}
			case "max-pxcor":
				if n, err := strconv.Atoi(vals[i]); err == nil {
					maxX = n
				}
			case "min-pycor":
				if n, err := strconv.Atoi(vals[i]); err == nil {
					minY = n
				}
			case "max-pycor":
				if n, err := strconv.Atoi(vals[i]); err == nil {
					maxY = n
				}
			}
		}
		if minX != w.MinPxcor || maxX != w.MaxPxcor || minY != w.MinPycor || maxY != w.MaxPycor {
			w.Resize(minX, maxX, minY, maxY, w.WrapX, w.WrapY)
		}
		for i, name := range header {
			if i >= len(vals) {
				break
			}
			if _, ok := w.globals[name]; !ok {
				continue
			}
			w.globals[name] = logoImportValue(vals[i])
		}
	}
	w.ClearTurtles()
	w.ClearDrawing()
	if rows := sections["PATCHES"]; len(rows) >= 2 {
		header := parseCSV(rows[0])
		col := indexCols(header)
		for _, row := range rows[1:] {
			fields := parseCSV(row)
			px, err1 := strconv.Atoi(field(fields, col, "pxcor"))
			py, err2 := strconv.Atoi(field(fields, col, "pycor"))
			if err1 != nil || err2 != nil {
				continue
			}
			p := w.GetPatch(px, py)
			if p == nil {
				continue
			}
			if c, err := strconv.ParseFloat(field(fields, col, "pcolor"), 64); err == nil {
				p.PColor = c
				p.HasRGB = false
			}
			if label := field(fields, col, "plabel"); label != "" {
				p.Label = Str(label)
			}
			if c, err := strconv.ParseFloat(field(fields, col, "plabel-color"), 64); err == nil {
				if p.Vars == nil {
					p.Vars = map[string]Value{}
				}
				p.Vars["plabel-color"] = Num(c)
			}
		}
	}
	if rows := sections["TURTLES"]; len(rows) >= 2 {
		header := parseCSV(rows[0])
		col := indexCols(header)
		for _, row := range rows[1:] {
			fields := parseCSV(row)
			if strings.TrimSpace(row) == "" {
				continue
			}
			who, err := strconv.Atoi(field(fields, col, "who"))
			if err != nil {
				continue
			}
			x, _ := strconv.ParseFloat(field(fields, col, "xcor"), 64)
			y, _ := strconv.ParseFloat(field(fields, col, "ycor"), 64)
			heading, _ := strconv.ParseFloat(field(fields, col, "heading"), 64)
			breed := breedName(field(fields, col, "breed"))
			t := w.CreateTurtle(breed, x, y, 0, int(heading))
			adoptWho(w, t, who)
			if c, err := strconv.ParseFloat(field(fields, col, "color"), 64); err == nil {
				t.Color = c
				t.HasRGB = false
			}
			if shape := field(fields, col, "shape"); shape != "" {
				t.Shape = shape
			}
			if size, err := strconv.ParseFloat(field(fields, col, "size"), 64); err == nil && size > 0 {
				t.Size = size
			}
			t.Heading = heading
			t.Label = Str(field(fields, col, "label"))
			t.Hidden = field(fields, col, "hidden?") == "true"
			if t.Vars == nil {
				t.Vars = map[string]Value{}
			}
			for _, name := range header {
				switch name {
				case "who", "color", "heading", "xcor", "ycor", "shape", "label", "label-color",
					"breed", "hidden?", "size", "pen-size", "pen-mode":
					continue
				}
				if i, ok := col[name]; ok && i < len(fields) && fields[i] != "" {
					t.Vars[name] = logoImportValue(fields[i])
				}
			}
		}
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

func breedName(s string) string {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "{breed ") && strings.HasSuffix(s, "}") {
		return strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(s, "{breed "), "}"))
	}
	if s == "{all-turtles}" || s == "" {
		return "turtles"
	}
	return s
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

func logoImportValue(s string) Value {
	switch s {
	case "true":
		return Bool(true)
	case "false":
		return Bool(false)
	case "nobody":
		return Nobody()
	}
	if n, err := strconv.ParseFloat(s, 64); err == nil {
		return Num(n)
	}
	return Str(s)
}
