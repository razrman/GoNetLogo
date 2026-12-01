// Package table is NetLogo's table extension.
//
// A table is a mutable insertion-ordered map. Keys are numbers, strings,
// booleans, or lists of those. Two variables can name the same table, and
// a put, remove, or clear through either one changes both.
package table

import (
	"encoding/json"
	"fmt"
	"strings"

	"gonetlogo/pkg/nl/ext"
)

func init() {
	ext.Register(ext.Extension{
		Name: "table",
		Prims: []ext.Prim{
			{Name: "make", Kind: ext.Reporter, Run: makeTable},
			{Name: "clear", Argc: 1, Kind: ext.Command, Run: clear},
			{Name: "put", Argc: 3, Kind: ext.Command, Run: put},
			{Name: "remove", Argc: 2, Kind: ext.Command, Run: remove},
			{Name: "get", Argc: 2, Kind: ext.Reporter, Run: get},
			{Name: "get-or-default", Argc: 3, Kind: ext.Reporter, Run: getOrDefault},
			{Name: "has-key?", Argc: 2, Kind: ext.Reporter, Run: hasKey},
			{Name: "keys", Argc: 1, Kind: ext.Reporter, Run: keys},
			{Name: "values", Argc: 1, Kind: ext.Reporter, Run: values},
			{Name: "length", Argc: 1, Kind: ext.Reporter, Run: length},
			{Name: "to-list", Argc: 1, Kind: ext.Reporter, Run: toList},
			{Name: "from-list", Argc: 1, Kind: ext.Reporter, Run: fromList},
			{Name: "counts", Argc: 1, Kind: ext.Reporter, Run: counts},
			{Name: "group-agents", Argc: 2, Kind: ext.Reporter, RepTask: true, Run: groupAgents},
			{Name: "group-items", Argc: 2, Kind: ext.Reporter, RepTask: true, Run: groupItems},
			{Name: "to-json", Argc: 1, Kind: ext.Reporter, Run: toJSON},
			{Name: "from-json", Argc: 1, Kind: ext.Reporter, Run: fromJSON},
		},
	})
}

// Table is one mutable map. Keys and values are host values.
type Table struct {
	keys []any
	vals []any
}

// New returns an empty table.
func New() *Table { return &Table{} }

func (t *Table) Len() int {
	if t == nil {
		return 0
	}
	return len(t.keys)
}

func (t *Table) find(k any, eq func(a, b any) bool) int {
	for i, key := range t.keys {
		if eq(key, k) {
			return i
		}
	}
	return -1
}

// Put inserts or replaces. An existing key keeps its position.
func (t *Table) Put(k, v any, eq func(a, b any) bool) {
	if i := t.find(k, eq); i >= 0 {
		t.vals[i] = v
		return
	}
	t.keys = append(t.keys, k)
	t.vals = append(t.vals, v)
}

func (t *Table) Get(k any, eq func(a, b any) bool) (any, bool) {
	i := t.find(k, eq)
	if i < 0 {
		return nil, false
	}
	return t.vals[i], true
}

// Remove deletes a key. ok is false when the key is absent.
func (t *Table) Remove(k any, eq func(a, b any) bool) bool {
	i := t.find(k, eq)
	if i < 0 {
		return false
	}
	t.keys = append(t.keys[:i], t.keys[i+1:]...)
	t.vals = append(t.vals[:i], t.vals[i+1:]...)
	return true
}

func (t *Table) Clear() {
	t.keys = nil
	t.vals = nil
}

func (t *Table) Keys() []any {
	if t == nil || len(t.keys) == 0 {
		return nil
	}
	return append([]any(nil), t.keys...)
}

func (t *Table) Values() []any {
	if t == nil || len(t.vals) == 0 {
		return nil
	}
	return append([]any(nil), t.vals...)
}

// Entry is one key and its value, in insertion order.
type Entry struct {
	Key any
	Val any
}

func (t *Table) Entries() []Entry {
	if t == nil {
		return nil
	}
	out := make([]Entry, len(t.keys))
	for i := range t.keys {
		out[i] = Entry{Key: t.keys[i], Val: t.vals[i]}
	}
	return out
}

// Dump prints a table the way NetLogo's print does.
func (t *Table) Dump(dump func(any) string) string {
	if t == nil || len(t.keys) == 0 {
		return "{{table: }}"
	}
	var b strings.Builder
	b.WriteString("{{table: ")
	for i := range t.keys {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteString(dump(t.keys[i]))
		b.WriteString(" -> ")
		b.WriteString(dump(t.vals[i]))
	}
	b.WriteString(" }}")
	return b.String()
}

func makeTable(ctx ext.Context, _ []any) (any, error) {
	return ctx.Wrap("table", New()), nil
}

func need(ctx ext.Context, v any, prim string) (*Table, error) {
	obj, ok := ctx.Unwrap(v, "table")
	if !ok {
		return nil, fmt.Errorf("%s expected a table, got %s", prim, ctx.TypeName(v))
	}
	t, ok := obj.(*Table)
	if !ok || t == nil {
		return nil, fmt.Errorf("%s expected a table, got %s", prim, ctx.TypeName(v))
	}
	return t, nil
}

func keyError(ctx ext.Context, v any) error {
	return fmt.Errorf("%s is not a valid table key (a table key may only be a number, a string, true or false, or a list whose items are valid keys)", ctx.Dump(v))
}

func requireKey(ctx ext.Context, v any) error {
	if !ctx.ValidKey(v) {
		return keyError(ctx, v)
	}
	return nil
}

func clear(ctx ext.Context, args []any) (any, error) {
	t, err := need(ctx, args[0], "table:clear")
	if err != nil {
		return nil, err
	}
	t.Clear()
	return nil, nil
}

func put(ctx ext.Context, args []any) (any, error) {
	t, err := need(ctx, args[0], "table:put")
	if err != nil {
		return nil, err
	}
	if err := requireKey(ctx, args[1]); err != nil {
		return nil, err
	}
	t.Put(args[1], args[2], ctx.Equals)
	return nil, nil
}

func remove(ctx ext.Context, args []any) (any, error) {
	t, err := need(ctx, args[0], "table:remove")
	if err != nil {
		return nil, err
	}
	if _, ok := t.Get(args[1], ctx.Equals); !ok {
		return nil, fmt.Errorf("table:remove found no value for %s", ctx.Dump(args[1]))
	}
	t.Remove(args[1], ctx.Equals)
	return nil, nil
}

func get(ctx ext.Context, args []any) (any, error) {
	t, err := need(ctx, args[0], "table:get")
	if err != nil {
		return nil, err
	}
	v, ok := t.Get(args[1], ctx.Equals)
	if !ok {
		return nil, fmt.Errorf("table:get found no value for %s", ctx.Dump(args[1]))
	}
	return v, nil
}

func getOrDefault(ctx ext.Context, args []any) (any, error) {
	t, err := need(ctx, args[0], "table:get-or-default")
	if err != nil {
		return nil, err
	}
	if v, ok := t.Get(args[1], ctx.Equals); ok {
		return v, nil
	}
	return args[2], nil
}

func hasKey(ctx ext.Context, args []any) (any, error) {
	t, err := need(ctx, args[0], "table:has-key?")
	if err != nil {
		return nil, err
	}
	_, ok := t.Get(args[1], ctx.Equals)
	return ctx.Bool(ok), nil
}

func keys(ctx ext.Context, args []any) (any, error) {
	t, err := need(ctx, args[0], "table:keys")
	if err != nil {
		return nil, err
	}
	return ctx.List(t.Keys()), nil
}

func values(ctx ext.Context, args []any) (any, error) {
	t, err := need(ctx, args[0], "table:values")
	if err != nil {
		return nil, err
	}
	return ctx.List(t.Values()), nil
}

func length(ctx ext.Context, args []any) (any, error) {
	t, err := need(ctx, args[0], "table:length")
	if err != nil {
		return nil, err
	}
	return ctx.Number(float64(t.Len())), nil
}

func toList(ctx ext.Context, args []any) (any, error) {
	t, err := need(ctx, args[0], "table:to-list")
	if err != nil {
		return nil, err
	}
	pairs := make([]any, 0, t.Len())
	for _, e := range t.Entries() {
		pairs = append(pairs, ctx.List([]any{e.Key, e.Val}))
	}
	return ctx.List(pairs), nil
}

func fromList(ctx ext.Context, args []any) (any, error) {
	items, ok := ctx.AsList(args[0])
	if !ok {
		return nil, fmt.Errorf("table:from-list expected a list, got %s", ctx.TypeName(args[0]))
	}
	t := New()
	for _, item := range items {
		pair, ok := ctx.AsList(item)
		if !ok || len(pair) != 2 {
			return nil, fmt.Errorf("table:from-list expected a list of pairs")
		}
		if err := requireKey(ctx, pair[0]); err != nil {
			return nil, err
		}
		t.Put(pair[0], pair[1], ctx.Equals)
	}
	return ctx.Wrap("table", t), nil
}

func counts(ctx ext.Context, args []any) (any, error) {
	items, ok := ctx.AsList(args[0])
	if !ok {
		return nil, fmt.Errorf("table:counts expected a list, got %s", ctx.TypeName(args[0]))
	}
	t := New()
	for _, item := range items {
		if err := requireKey(ctx, item); err != nil {
			return nil, err
		}
		n := 0.0
		if v, ok := t.Get(item, ctx.Equals); ok {
			n, _ = ctx.AsNumber(v)
		}
		t.Put(item, ctx.Number(n+1), ctx.Equals)
	}
	return ctx.Wrap("table", t), nil
}

func groupAgents(ctx ext.Context, args []any) (any, error) {
	if !ctx.IsAgentset(args[0]) {
		return nil, fmt.Errorf("table:group-agents expected an agentset, got %s", ctx.TypeName(args[0]))
	}
	t := New()
	for _, agent := range ctx.Agents(args[0]) {
		key, err := ctx.RunReporter(args[1], agent, nil)
		if err != nil {
			return nil, err
		}
		if err := requireKey(ctx, key); err != nil {
			return nil, err
		}
		var group []any
		if v, ok := t.Get(key, ctx.Equals); ok {
			group = ctx.Agents(v)
		}
		group = append(group, agent)
		t.Put(key, ctx.AgentsetLike(args[0], group), ctx.Equals)
	}
	return ctx.Wrap("table", t), nil
}

func groupItems(ctx ext.Context, args []any) (any, error) {
	items, ok := ctx.AsList(args[0])
	if !ok {
		return nil, fmt.Errorf("table:group-items expected a list, got %s", ctx.TypeName(args[0]))
	}
	t := New()
	for _, item := range items {
		key, err := ctx.RunReporter(args[1], nil, []any{item})
		if err != nil {
			return nil, err
		}
		if err := requireKey(ctx, key); err != nil {
			return nil, err
		}
		var group []any
		if v, ok := t.Get(key, ctx.Equals); ok {
			group, _ = ctx.AsList(v)
		}
		group = append(group, item)
		t.Put(key, ctx.List(group), ctx.Equals)
	}
	return ctx.Wrap("table", t), nil
}

func toJSON(ctx ext.Context, args []any) (any, error) {
	if _, err := need(ctx, args[0], "table:to-json"); err != nil {
		return nil, err
	}
	var b strings.Builder
	if err := writeJSON(ctx, &b, args[0]); err != nil {
		return nil, err
	}
	return ctx.String(b.String()), nil
}

func writeJSON(ctx ext.Context, b *strings.Builder, v any) error {
	if obj, ok := ctx.Unwrap(v, "table"); ok {
		t := obj.(*Table)
		b.WriteByte('{')
		for i, e := range t.Entries() {
			if i > 0 {
				b.WriteByte(',')
			}
			key, ok := ctx.AsString(e.Key)
			if !ok {
				return fmt.Errorf("table:to-json keys must be strings, got %s", ctx.TypeName(e.Key))
			}
			kb, err := json.Marshal(key)
			if err != nil {
				return err
			}
			b.Write(kb)
			b.WriteByte(':')
			if err := writeJSON(ctx, b, e.Val); err != nil {
				return err
			}
		}
		b.WriteByte('}')
		return nil
	}
	if items, ok := ctx.AsList(v); ok {
		b.WriteByte('[')
		for i, item := range items {
			if i > 0 {
				b.WriteByte(',')
			}
			if err := writeJSON(ctx, b, item); err != nil {
				return err
			}
		}
		b.WriteByte(']')
		return nil
	}
	if n, ok := ctx.AsNumber(v); ok {
		nb, err := json.Marshal(n)
		if err != nil {
			return err
		}
		b.Write(nb)
		return nil
	}
	if s, ok := ctx.AsString(v); ok {
		sb, err := json.Marshal(s)
		if err != nil {
			return err
		}
		b.Write(sb)
		return nil
	}
	if bo, ok := ctx.AsBool(v); ok {
		if bo {
			b.WriteString("true")
		} else {
			b.WriteString("false")
		}
		return nil
	}
	if ctx.IsNobody(v) {
		b.WriteString("null")
		return nil
	}
	return fmt.Errorf("table:to-json cannot encode %s", ctx.TypeName(v))
}

func fromJSON(ctx ext.Context, args []any) (any, error) {
	s, ok := ctx.AsString(args[0])
	if !ok {
		return nil, fmt.Errorf("table:from-json expected a string, got %s", ctx.TypeName(args[0]))
	}
	dec := json.NewDecoder(strings.NewReader(s))
	dec.UseNumber()
	tok, err := dec.Token()
	if err != nil {
		return nil, fmt.Errorf("table:from-json: %s", err.Error())
	}
	delim, ok := tok.(json.Delim)
	if !ok || delim != '{' {
		return nil, fmt.Errorf("table:from-json expected a JSON object")
	}
	obj, err := readObject(ctx, dec)
	if err != nil {
		return nil, err
	}
	if dec.More() {
		return nil, fmt.Errorf("table:from-json found extra data after the JSON object")
	}
	return obj, nil
}

func readObject(ctx ext.Context, dec *json.Decoder) (any, error) {
	t := New()
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			return nil, fmt.Errorf("table:from-json: %s", err.Error())
		}
		key, ok := tok.(string)
		if !ok {
			return nil, fmt.Errorf("table:from-json expected a string key")
		}
		val, err := readJSON(ctx, dec)
		if err != nil {
			return nil, err
		}
		t.Put(ctx.String(key), val, ctx.Equals)
	}
	tok, err := dec.Token()
	if err != nil {
		return nil, fmt.Errorf("table:from-json: %s", err.Error())
	}
	if delim, ok := tok.(json.Delim); !ok || delim != '}' {
		return nil, fmt.Errorf("table:from-json expected the end of an object")
	}
	return ctx.Wrap("table", t), nil
}

func readJSON(ctx ext.Context, dec *json.Decoder) (any, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, fmt.Errorf("table:from-json: %s", err.Error())
	}
	switch t := tok.(type) {
	case json.Delim:
		if t == '{' {
			return readObject(ctx, dec)
		}
		if t == '[' {
			return readArray(ctx, dec)
		}
		return nil, fmt.Errorf("table:from-json found an unexpected %s", string(t))
	case string:
		return ctx.String(t), nil
	case json.Number:
		f, err := t.Float64()
		if err != nil {
			return nil, fmt.Errorf("table:from-json: %s", err.Error())
		}
		return ctx.Number(f), nil
	case bool:
		return ctx.Bool(t), nil
	case nil:
		return ctx.Nobody(), nil
	default:
		return nil, fmt.Errorf("table:from-json cannot read %T", tok)
	}
}

func readArray(ctx ext.Context, dec *json.Decoder) (any, error) {
	var items []any
	for dec.More() {
		v, err := readJSON(ctx, dec)
		if err != nil {
			return nil, err
		}
		items = append(items, v)
	}
	tok, err := dec.Token()
	if err != nil {
		return nil, fmt.Errorf("table:from-json: %s", err.Error())
	}
	if delim, ok := tok.(json.Delim); !ok || delim != ']' {
		return nil, fmt.Errorf("table:from-json expected the end of an array")
	}
	return ctx.List(items), nil
}
