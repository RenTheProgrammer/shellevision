package clawd

import (
	"flag"
	"image"
	"image/color"
	"image/gif"
	"os"
	"path/filepath"
	"testing"

	"github.com/RenTheProgrammer/shellevision/internal/ansi"
	names "github.com/RenTheProgrammer/shellevision/internal/phase"
)

const docsFolder = "../../docs"

var docs = flag.Bool("docs", false, "draw the pictures of the README again")

// clipOf is one Clawd in a picture for the README.
type clipOf struct {
	scene string
	his   Look
	tier  string
	body  ansi.RGB
}

// TestDocs draws the README's animations: go test -run TestDocs . -docs
func TestDocs(t *testing.T) {
	if !*docs {
		t.Skip("only with -docs")
	}
	plainOne := Look{Species: "classic"}
	teal, violet := ansi.RGB{79, 209, 197}, ansi.RGB{183, 148, 246}
	for name, clips := range map[string][]clipOf{
		"spell":         {{"casting", Look{Species: "classic", Hat: "top hat"}, "", ansi.Orange}, {"appearing", Look{Species: "cat"}, "", ansi.Orange}},
		"handover":      {{"handing over", Look{Species: "cat"}, "", ansi.Orange}, {"receiving", Look{Species: "classic", Hat: "top hat"}, "", ansi.Orange}},
		"stuck":         {{"stuck", plainOne, "", ansi.Orange}},
		"running-tests": {{"running tests", plainOne, "", ansi.Orange}},
		"writing-code":  {{"writing code", Look{Species: "bot", Glasses: "square"}, "", ansi.Orange}},
		"reading":       {{"reading", Look{Species: "cat", Glasses: "round"}, "", ansi.Orange}},
		"searching":     {{"searching code", Look{Species: "bean", Hat: "cap"}, "", ansi.Orange}},
		"web":           {{"searching the web", Look{Species: "pup"}, "", ansi.Orange}},
		"git":           {{"git", Look{Species: "imp"}, "", ansi.Orange}},
		"building":      {{"building", Look{Species: "classic", Hat: "bowler"}, "", ansi.Orange}},
		"plumbing":      {{"plumbing", Look{Species: "classic", Hat: "cap"}, "", ansi.Orange}},
		"cheering":      {{"cheering", plainOne, "", ansi.Orange}},
		"falling":       {{"falling", plainOne, "", ansi.Orange}},
		"waiting":       {{names.WaitingForYou, Look{Species: "cat"}, "", ansi.Orange}},
		"looks": {{"starting", Look{Species: "cat", Hat: "crown"}, "", teal}, {"starting", Look{Species: "imp", Glasses: "shades"}, "", violet},
			{"starting", Look{Species: "bot", Hat: "top hat"}, "shiny", ansi.Orange}, {"starting", Look{Species: "pup", Glasses: "round"}, "cosmic", ansi.Orange}, {"starting", Look{Species: "bean"}, "ghost", ansi.Orange}},
	} {
		if err := animate(filepath.Join(docsFolder, name+".gif"), clips, 4); err != nil {
			t.Error(err)
		}
	}
}

// animate writes one loop of the clips, side by side on a dark ground.
func animate(path string, clips []clipOf, scale int) error {
	const margin = 2
	ground := color.RGBA{24, 24, 27, 255}
	width, rare := margin, false
	for _, c := range clips {
		rare = rare || c.tier != ""
		width += ArtWidth(c.scene) + margin
	}
	high := ArtH - ArtTop + 2*margin
	movie := gif.GIF{}
	for k := range Loop {
		palette, index := color.Palette{ground}, map[color.RGBA]uint8{ground: 0}
		frame := image.NewPaletted(image.Rect(0, 0, width*scale, high*scale), nil)
		left := margin
		for _, c := range clips {
			for at, p := range (Pose{c.his, c.tier, k, c.scene, c.body, ansi.Green, ""}).Draw() {
				mix := func(i int, under uint8) uint8 { return uint8((p[i]*p[3] + int(under)*(255-p[3])) / 255) }
				colour := color.RGBA{mix(0, ground.R), mix(1, ground.G), mix(2, ground.B), 255}
				if rare { // they have more colours than fit in a GIF
					colour.R, colour.G, colour.B = colour.R&^15+8, colour.G&^15+8, colour.B&^15+8
				}
				n, known := index[colour]
				if !known {
					if len(palette) < 256 {
						n = uint8(len(palette))
						palette = append(palette, colour)
					} else {
						n = uint8(palette.Index(colour))
					}
					index[colour] = n
				}
				for x := range scale {
					for y := range scale {
						frame.SetColorIndex((left+at.x)*scale+x, (margin+at.y-ArtTop)*scale+y, n)
					}
				}
			}
			left += ArtWidth(c.scene) + margin
		}
		frame.Palette = palette
		movie.Image = append(movie.Image, frame)
		movie.Delay = append(movie.Delay, 8) // 12.5 a second, as in the terminal
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := gif.EncodeAll(f, &movie); err != nil {
		return err
	}
	return f.Close()
}
