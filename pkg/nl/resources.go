package nl

import (
	"encoding/xml"
	"strings"
)

// Resource is one file bundled with a .nlogox model.
type Resource struct {
	Name string
	Ext  string
	Data string
}

func (m *FileModel) readResources(dec *xml.Decoder) error {
	for {
		tok, err := dec.Token()
		if err != nil {
			return err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			if t.Name.Local != "resource" {
				if err := dec.Skip(); err != nil {
					return err
				}
				continue
			}
			name := attr(t, "name")
			ext := attr(t, "extension")
			var body string
			if err := dec.DecodeElement(&body, &t); err != nil {
				return err
			}
			m.Resources = append(m.Resources, Resource{
				Name: name,
				Ext:  ext,
				Data: resourceBody(ext, body),
			})
		case xml.EndElement:
			if t.Name.Local == "resources" {
				return nil
			}
		}
	}
}

func resourceBody(ext, body string) string {
	if textResource(ext) {
		return body
	}
	return stripResourceSpace(body)
}

func textResource(ext string) bool {
	switch strings.ToLower(strings.TrimPrefix(ext, ".")) {
	case "", "txt", "text", "csv", "json", "xml", "html", "htm", "md", "nls",
		"asc", "prj", "log", "nlogo", "nlogo3d", "yaml", "yml", "properties", "conf", "ini":
		return true
	default:
		return false
	}
}

func stripResourceSpace(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		switch r {
		case ' ', '\n', '\r', '\t':
			continue
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func (vm *VM) setResources(rs []Resource) {
	if vm == nil {
		return
	}
	vm.resources = append([]Resource(nil), rs...)
	vm.resourceBy = map[string]string{}
	for _, r := range rs {
		vm.resourceBy[r.Name] = r.Data
	}
}

func (vm *VM) resource(name string) (string, bool) {
	if vm == nil || vm.resourceBy == nil {
		return "", false
	}
	s, ok := vm.resourceBy[name]
	return s, ok
}

func (vm *VM) resourceNames() []string {
	if vm == nil {
		return nil
	}
	names := make([]string, len(vm.resources))
	for i, r := range vm.resources {
		names[i] = r.Name
	}
	return names
}
