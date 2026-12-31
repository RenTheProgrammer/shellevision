//go:build js && wasm

// The gallery is a web page that plays every pixel animation. This part runs in the browser: it gives the page the
// program's own drawings. Build it with scripts/gallery.sh.
package main

import (
	"syscall/js"

	"github.com/RenTheProgrammer/shellevision/internal/ansi"
	"github.com/RenTheProgrammer/shellevision/internal/clawd"
)

func main() {
	species, hats, glasses := clawd.Wardrobe()
	colours := map[string]ansi.RGB{}
	var names []string
	for _, c := range clawd.Colours {
		colours[c.Name] = c.RGB
		names = append(names, c.Name)
	}
	js.Global().Set("clawd", map[string]any{
		"species": list(species), "hats": list(hats), "glasses": list(glasses), "colours": list(names),
		"tiers": list(append([]string{""}, clawd.Tiers...)), "moods": list(clawd.Moods()),
		"loop": clawd.Loop, "height": clawd.ArtH - clawd.ArtTop,
		"width": js.FuncOf(func(_ js.Value, args []js.Value) any { return clawd.ArtWidth(args[0].String()) }),
		"walks": js.FuncOf(func(_ js.Value, args []js.Value) any { return clawd.Walks(args[0].String()) }),
		// draw({species, eyes, arms, legs, hat, glasses, colour, tier}, scene, frame, mood) gives the RGBA bytes of a picture
		"draw": js.FuncOf(func(_ js.Value, args []js.Value) any {
			his, scene := args[0], args[1].String()
			text := func(name string) string { return his.Get(name).String() }
			art := clawd.Pose{
				His:  clawd.NewLook(text("species"), his.Get("eyes").Int(), his.Get("arms").Int(), his.Get("legs").Int(), text("hat"), text("glasses")),
				Tier: text("tier"), K: args[2].Int(), Mode: scene, Body: colours[text("colour")], Accent: ansi.RGB{52, 211, 190}, Mood: args[3].String(),
			}.Draw().Scaled(clawd.ArtWidth(scene), 1, false, clawd.ArtTop)
			bytes := js.Global().Get("Uint8ClampedArray").New(len(art))
			js.CopyBytesToJS(bytes, art)
			return bytes
		}),
	})
	select {} // the page calls the functions above
}

func list(texts []string) []any {
	out := make([]any, len(texts))
	for i, t := range texts {
		out[i] = t
	}
	return out
}
