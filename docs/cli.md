# The golor command

Convert a color, check a pair of colors, look at swatches, or take the colors of a picture, without writing Go. See [Install](install.md).

`--json` works with every command, and `golor completion` writes a shell completion script. Errors go to standard error and the exit code is 1.

Where a color is expected you can give hex, with or without `#`, or CSS text such as `tomato` or `"rgb(0 0 255 / 80%)"`. Quote a color that has `#`, spaces or brackets.

## convert

```sh
golor convert "#ff6b35" --to hsl
golor convert "hsl(9 100% 60% / 80%)" --from css --to cmyk --json
golor convert "oklch(70% 0.15 150)" --to p3
echo tomato | golor convert --to oklch
```

Without a color argument, `convert` reads standard input.

| Flag | Values | Default |
|---|---|---|
| `--from` | `auto`, `hex`, `rgb`, `hsl`, `named`, `css` | `auto` |
| `--to` | `hex`, `rgb`, `hsl`, `hsv`, `lab`, `lch`, `oklab`, `oklch`, `p3`, `xyz`, `cmyk` | `hex` |

## contrast

```sh
golor contrast "#ffffff" "#000000"
golor contrast "#ffffff" "#777777" --json
golor contrast "#777777" "#ffffff" --enforce 4.5
```

The foreground comes first. The output has the WCAG 2 ratio, whether it passes AA (4.5) and AAA (7), and the APCA value. `--enforce RATIO` adds a foreground color that meets the ratio, and says whether it does.

## preview

```sh
golor preview "#ff0000" tomato "rgb(0 0 255 / 80%)"
golor preview "#ff0000" --color-mode 256 --nearest-name
```

| Flag | What it does | Default |
|---|---|---|
| `--color-mode` | `auto`, `truecolor` or `256` | `auto` |
| `--nearest-name` | Adds the nearest CSS named color | off |

`auto` uses 24-bit color if `COLORTERM` or `TERM` says the terminal has it, and 256 colors if not. A swatch does not show alpha.

## palette

```sh
golor palette wallpaper.png
golor palette wallpaper.png -n 6 --algorithm kmeans
golor palette wallpaper.png -n 6 --json
```

It reads JPEG, PNG, GIF, WebP, BMP and TIFF. Of an animated GIF it reads the first frame.

| Flag | What it does | Default |
|---|---|---|
| `-n`, `--n` | How many colors, at most | 5 |
| `--algorithm` | `median-cut`, `kmeans` or `octree` | `median-cut` |
| `--color-mode` | As for `preview` | `auto` |
| `--nearest-name` | Adds the nearest CSS named color | off |

## In your own program

The `ansi` package gives the same swatch codes:

```go
import "github.com/0mega24/golor/v2/ansi"

swatch := ansi.Background(golor.RGB(255, 0, 0)) + "  " + ansi.Reset
```
