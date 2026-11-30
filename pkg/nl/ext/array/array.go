// Package array is NetLogo's array extension.
//
// An array has a fixed length and is mutable. array:set changes the array
// in place, so every variable that names it sees the new item.
package array

import (
	"fmt"
	"strings"

	"gonetlogo/pkg/nl/ext"
)

func init() {
	ext.Register(ext.Extension{
		Name: "array",
		Prims: []ext.Prim{
			{Name: "from-list", Argc: 1, Kind: ext.Reporter, Run: fromList},
			{Name: "item", Argc: 2, Kind: ext.Reporter, Run: item},
			{Name: "set", Argc: 3, Kind: ext.Command, Run: set},
			{Name: "length", Argc: 1, Kind: ext.Reporter, Run: length},
			{Name: "to-list", Argc: 1, Kind: ext.Reporter, Run: toList},
		},
	})
}

// Array is a fixed sequence of host values. Index 0 is the first item.
type Array struct {
	items []any
}

// FromList copies items into a new array.
func FromList(items []any) *Array {
	return &Array{items: append([]any(nil), items...)}
}

func (a *Array) Len() int {
	if a == nil {
		return 0
	}
	return len(a.items)
}

func (a *Array) Item(i int) (any, bool) {
	if a == nil || i < 0 || i >= len(a.items) {
		return nil, false
	}
	return a.items[i], true
}

func (a *Array) Set(i int, v any) bool {
	if a == nil || i < 0 || i >= len(a.items) {
		return false
	}
	a.items[i] = v
	return true
}

func (a *Array) Items() []any {
	if a == nil {
		return nil
	}
	return append([]any(nil), a.items...)
}

// Dump prints an array the way NetLogo's print does.
func (a *Array) Dump(dump func(any) string) string {
	parts := make([]string, len(a.items))
	for i, item := range a.items {
		parts[i] = dump(item)
	}
	return "{{array: " + strings.Join(parts, " ") + "}}"
}

func need(ctx ext.Context, v any, prim string) (*Array, error) {
	obj, ok := ctx.Unwrap(v, "array")
	if !ok {
		return nil, fmt.Errorf("%s expected an array, got %s", prim, ctx.TypeName(v))
	}
	a, ok := obj.(*Array)
	if !ok || a == nil {
		return nil, fmt.Errorf("%s expected an array, got %s", prim, ctx.TypeName(v))
	}
	return a, nil
}

func fromList(ctx ext.Context, args []any) (any, error) {
	items, ok := ctx.AsList(args[0])
	if !ok {
		return nil, fmt.Errorf("array:from-list expected a list, got %s", ctx.TypeName(args[0]))
	}
	return ctx.Wrap("array", FromList(items)), nil
}

func indexOf(ctx ext.Context, v any, prim string, n int) (int, error) {
	i, ok := ctx.AsInt(v)
	if !ok {
		return 0, fmt.Errorf("%s expected an integer index, got %s", prim, ctx.TypeName(v))
	}
	if i < 0 || i >= n {
		return 0, fmt.Errorf("%s index %d is out of range for an array of length %d", prim, i, n)
	}
	return i, nil
}

func item(ctx ext.Context, args []any) (any, error) {
	a, err := need(ctx, args[0], "array:item")
	if err != nil {
		return nil, err
	}
	i, err := indexOf(ctx, args[1], "array:item", a.Len())
	if err != nil {
		return nil, err
	}
	v, _ := a.Item(i)
	return v, nil
}

func set(ctx ext.Context, args []any) (any, error) {
	a, err := need(ctx, args[0], "array:set")
	if err != nil {
		return nil, err
	}
	i, err := indexOf(ctx, args[1], "array:set", a.Len())
	if err != nil {
		return nil, err
	}
	a.Set(i, args[2])
	return nil, nil
}

func length(ctx ext.Context, args []any) (any, error) {
	a, err := need(ctx, args[0], "array:length")
	if err != nil {
		return nil, err
	}
	return ctx.Number(float64(a.Len())), nil
}

func toList(ctx ext.Context, args []any) (any, error) {
	a, err := need(ctx, args[0], "array:to-list")
	if err != nil {
		return nil, err
	}
	return ctx.List(a.Items()), nil
}
