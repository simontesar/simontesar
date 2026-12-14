# AGENTS.md

This repository is the GitHub profile README for github.com/simontesar.

## Pixel-art headers

The images in `assets/pixel` are generated, never edit them by hand. After
adding or removing photos in `assets/originals` (gitignored, local only), regenerate them from the
repository root:

    go run ./cmd/pixelheader

For each photo the tool picks a landscape 8:3 cutout with smartcrop, renders
it as pixel art and writes `assets/pixel/<photo>.png`. One image is embedded
at the top of `README.md` between the `pixel-header` markers; choose it with
`-embed IMG_1234.png`. Run `go run ./cmd/pixelheader -h` for all options
(width, scale, palette size).

The `Rotate header` workflow (`.github/workflows/rotate-header.yml`) switches the embedded image daily between the committed files in `assets/pixel`, so CI never needs the originals. It commits the README change as github-actions[bot].
