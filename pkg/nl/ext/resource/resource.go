package resource

import (
	"fmt"

	"gonetlogo/pkg/nl/ext"
)

func init() {
	ext.Register(ext.Extension{
		Name: "resource",
		Prims: []ext.Prim{
			{Name: "get", Argc: 1, Kind: ext.Reporter, Run: get},
			{Name: "list", Kind: ext.Reporter, Run: list},
		},
	})
}

func get(ctx ext.Context, args []any) (any, error) {
	name, ok := ctx.AsString(args[0])
	if !ok {
		return nil, fmt.Errorf("resource:get expected a resource name, got %s", ctx.TypeName(args[0]))
	}
	data, ok := ctx.Resource(name)
	if !ok {
		return nil, fmt.Errorf("resource:get: there is no resource named %q", name)
	}
	return ctx.String(data), nil
}

func list(ctx ext.Context, _ []any) (any, error) {
	names := ctx.ResourceNames()
	items := make([]any, len(names))
	for i, name := range names {
		items[i] = ctx.String(name)
	}
	return ctx.List(items), nil
}
