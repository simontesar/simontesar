// Command pixelheader builds the pixel-art headers of the profile README.
//
// For every photo in assets/originals it picks the most relevant landscape 8:3
// (width:height) cutout with smartcrop (content-aware: detail, colour,
// composition), shrinks it to a small pixel grid, reduces it to a limited
// palette and writes it to assets/pixel/<photo>.png. One of the images is
// embedded at the top of README.md between the pixel-header markers.
//
// Run from the repository root: go run ./cmd/pixelheader
package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/disintegration/imaging"
	"github.com/ericpauley/go-quantize/quantize"
	"github.com/muesli/smartcrop"
	"github.com/muesli/smartcrop/nfnt"
)

const (
	markStart = "<!-- pixel-header:start -->"
	markEnd   = "<!-- pixel-header:end -->"
)

func main() {
	photos := flag.String("photos", "assets/originals", "folder with the source photos (gitignored)")
	outDir := flag.String("out", "assets/pixel", "folder for the pixel-art images")
	readme := flag.String("readme", "README.md", "README to embed the header in (empty: skip)")
	embedName := flag.String("embed", "", "pixel-art image to embed, e.g. IMG_0042.png (default: the first one)")
	width := flag.Int("width", 256, "pixel-art width; height is width*3/8")
	scale := flag.Int("scale", 6, "nearest-neighbour upscale factor of the output")
	colors := flag.Int("colors", 48, "palette size per image")
	flag.Parse()

	files, err := filepath.Glob(filepath.Join(*photos, "*"))
	if err != nil {
		log.Fatal(err)
	}
	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		log.Fatal(err)
	}
	analyzer := smartcrop.NewAnalyzer(nfnt.NewDefaultResizer())
	height := *width * 3 / 8

	var written []string
	for _, f := range files {
		img, err := imaging.Open(f, imaging.AutoOrientation(true))
		if err != nil {
			continue // not an image (.DS_Store and friends)
		}
		box, err := analyzer.FindBestCrop(img, 8, 3)
		if err != nil {
			log.Fatalf("%s: %v", f, err)
		}
		px := imaging.Resize(imaging.Crop(img, box), *width, height, imaging.Box)
		px = imaging.AdjustSaturation(imaging.AdjustContrast(px, 15), 25)

		palette := quantize.MedianCutQuantizer{}.Quantize(make(color.Palette, 0, *colors), px)
		paletted := image.NewPaletted(px.Bounds(), palette)
		draw.Draw(paletted, px.Bounds(), px, image.Point{}, draw.Src) // no dithering: crisp pixels
		out := imaging.Resize(paletted, *width**scale, height**scale, imaging.NearestNeighbor)

		name := strings.TrimSuffix(filepath.Base(f), filepath.Ext(f)) + ".png"
		path := filepath.Join(*outDir, name)
		if err := imaging.Save(out, path); err != nil {
			log.Fatal(err)
		}
		written = append(written, path)
		fmt.Printf("%s: cutout %v -> %s\n", filepath.Base(f), box, path)
	}
	if len(written) == 0 {
		log.Fatalf("no photos found in %s", *photos)
	}

	if *readme == "" {
		return
	}
	chosen := written[0]
	if *embedName != "" {
		chosen = filepath.Join(*outDir, *embedName)
		if _, err := os.Stat(chosen); err != nil {
			log.Fatal(err)
		}
	}
	rel, err := filepath.Rel(filepath.Dir(*readme), chosen)
	if err != nil {
		log.Fatal(err)
	}
	if err := embed(*readme, filepath.ToSlash(rel)); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("embedded %s in %s\n", chosen, *readme)
}

// embed puts the header image between the markers at the top of the README,
// adding the markers if they are missing.
func embed(readme, src string) error {
	block := markStart + "\n<p align=\"center\"><img src=\"" + src +
		"\" alt=\"Pixel-art header made from one of my photos\" width=\"100%\"></p>\n" + markEnd
	data, err := os.ReadFile(readme)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	text := string(data)
	re := regexp.MustCompile("(?s)" + regexp.QuoteMeta(markStart) + ".*?" + regexp.QuoteMeta(markEnd))
	if re.MatchString(text) {
		text = re.ReplaceAllLiteralString(text, block)
	} else if strings.TrimSpace(text) == "" {
		text = block + "\n"
	} else {
		text = block + "\n\n" + strings.TrimLeft(text, "\n")
	}
	return os.WriteFile(readme, []byte(text), 0o644)
}
