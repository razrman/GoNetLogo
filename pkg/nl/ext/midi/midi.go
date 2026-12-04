package midi

import (
	"fmt"

	"gonetlogo/pkg/nl/ext"
)

func init() {
	ext.Register(ext.Extension{
		Name: "midi",
		Prims: []ext.Prim{
			{Name: "load", Argc: 1, Kind: ext.Reporter, Run: load},
			{Name: "song?", Argc: 1, Kind: ext.Reporter, Run: isSong},
			{Name: "notes", Argc: 1, Kind: ext.Reporter, Run: notes},
			{Name: "note-programs", Argc: 1, Kind: ext.Reporter, Run: notePrograms},
			{Name: "tracks", Argc: 1, Kind: ext.Reporter, Run: tracks},
			{Name: "channels", Argc: 1, Kind: ext.Reporter, Run: channels},
			{Name: "files", Argc: 1, Kind: ext.Reporter, Run: files},
			{Name: "groups", Kind: ext.Reporter, Run: groups},
			{Name: "base", Kind: ext.Reporter, Run: base},
			{Name: "file-url", Argc: 2, Kind: ext.Reporter, Run: fileURL},
		},
	})
}

// The server fetches only an https URL on the MIDI host, under /assets/.
// GONETLOGO_MIDI_ALLOWED_HOSTS adds hosts for development. Plain http is
// limited to localhost. A bundled resource is read from the model. A
// file path is refused. The browser does not fetch the MIDI.

func load(ctx ext.Context, args []any) (any, error) {
	src, ok := ctx.AsString(args[0])
	if !ok {
		return nil, fmt.Errorf("midi:load expected a URL, resource, or file, got %s", ctx.TypeName(args[0]))
	}
	body, err := readSource(ctx, src)
	if err != nil {
		return nil, err
	}
	song, err := Parse(body)
	if err != nil {
		return nil, err
	}
	return ctx.Wrap("midi", song), nil
}

func isSong(ctx ext.Context, args []any) (any, error) {
	_, ok := songFrom(ctx, args[0])
	return ctx.Bool(ok), nil
}

func notes(ctx ext.Context, args []any) (any, error) {
	song, err := needSong(ctx, args[0], "midi:notes")
	if err != nil {
		return nil, err
	}
	items := make([]any, len(song.Notes))
	for i, n := range song.Notes {
		items[i] = ctx.List([]any{
			ctx.Number(n.Start),
			ctx.Number(n.Duration),
			ctx.Number(float64(n.Pitch)),
			ctx.Number(float64(n.Velocity)),
			ctx.Number(float64(n.Track)),
			ctx.Number(float64(n.Channel)),
		})
	}
	return ctx.List(items), nil
}

func notePrograms(ctx ext.Context, args []any) (any, error) {
	song, err := needSong(ctx, args[0], "midi:note-programs")
	if err != nil {
		return nil, err
	}
	items := make([]any, len(song.Notes))
	for i, n := range song.Notes {
		items[i] = ctx.String(ProgramName(n.Channel, n.Program))
	}
	return ctx.List(items), nil
}

func tracks(ctx ext.Context, args []any) (any, error) {
	song, err := needSong(ctx, args[0], "midi:tracks")
	if err != nil {
		return nil, err
	}
	items := make([]any, len(song.Tracks))
	for i, t := range song.Tracks {
		items[i] = ctx.List([]any{
			ctx.Number(float64(t.Index)),
			ctx.Number(float64(t.Notes)),
			ctx.String(trackName(t)),
			ctx.Number(float64(t.Channel)),
		})
	}
	return ctx.List(items), nil
}

func channels(ctx ext.Context, args []any) (any, error) {
	song, err := needSong(ctx, args[0], "midi:channels")
	if err != nil {
		return nil, err
	}
	items := make([]any, len(song.Channels))
	for i, c := range song.Channels {
		name := ProgramName(c.Index, c.Program)
		if c.DrumKit {
			name = "STANDARD DRUM KIT"
		}
		items[i] = ctx.List([]any{
			ctx.Number(float64(c.Index)),
			ctx.Number(float64(c.Notes)),
			ctx.String(name),
		})
	}
	return ctx.List(items), nil
}

func trackName(t Track) string {
	if t.Notes == 0 {
		return "ACOUSTIC GRAND PIANO"
	}
	if t.DrumKit {
		return "STANDARD DRUM KIT"
	}
	return ProgramName(t.Channel, t.Program)
}

func files(ctx ext.Context, args []any) (any, error) {
	folder, ok := ctx.AsString(args[0])
	if !ok {
		return nil, fmt.Errorf("midi:files expected a folder name, got %s", ctx.TypeName(args[0]))
	}
	names, err := ListFiles(folder)
	if err != nil {
		return nil, err
	}
	items := make([]any, len(names))
	for i, name := range names {
		items[i] = ctx.String(name)
	}
	return ctx.List(items), nil
}

func base(ctx ext.Context, _ []any) (any, error) {
	return ctx.String(Base()), nil
}

// groups reports the folder menu as a list of [label slug] pairs.
// The order is the menu order. The first pair is the default.
// A failed fetch of assets/midi/manifest.json returns the built-in six.
func groups(ctx ext.Context, _ []any) (any, error) {
	rows := Groups()
	items := make([]any, len(rows))
	for i, g := range rows {
		items[i] = ctx.List([]any{ctx.String(g.Label), ctx.String(g.Slug)})
	}
	return ctx.List(items), nil
}

func fileURL(ctx ext.Context, args []any) (any, error) {
	folder, ok := ctx.AsString(args[0])
	if !ok {
		return nil, fmt.Errorf("midi:file-url expected a folder name, got %s", ctx.TypeName(args[0]))
	}
	name, ok := ctx.AsString(args[1])
	if !ok {
		return nil, fmt.Errorf("midi:file-url expected a file name, got %s", ctx.TypeName(args[1]))
	}
	raw, err := FileURL(folder, name)
	if err != nil {
		return nil, err
	}
	return ctx.String(raw), nil
}

func songFrom(ctx ext.Context, v any) (*Song, bool) {
	obj, ok := ctx.Unwrap(v, "midi")
	if !ok {
		return nil, false
	}
	song, ok := obj.(*Song)
	if !ok || song == nil {
		return nil, false
	}
	return song, true
}

func needSong(ctx ext.Context, v any, prim string) (*Song, error) {
	song, ok := songFrom(ctx, v)
	if !ok {
		return nil, fmt.Errorf("%s expected a song from midi:load, got %s", prim, ctx.TypeName(v))
	}
	return song, nil
}
