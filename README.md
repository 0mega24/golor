# golor

A Go library and a command line tool for color: parse, change, convert, mix, and check contrast.
For Go programs that work with color, such as theme generators, terminal tools and accessibility checks.

```go
package main

import (
    "fmt"

    "github.com/0mega24/golor/v2"
    "github.com/0mega24/golor/v2/contrast"
)

func main() {
    fg, err := golor.Named("tomato")
    if err != nil {
        panic(err)
    }
    bg := golor.RGB(255, 255, 255)
    fmt.Printf("%s %.2f\n", fg, contrast.Ratio(fg, bg)) // #ff6347 2.95
    fmt.Println(contrast.EnforceContrast(fg, bg, 4.5)) // #ca4e38
}
```

Documentation: <https://docs.omega24.dev/golor/>

## Install

The library, with Go 1.26.1 or later:

```sh
go get github.com/0mega24/golor/v2
```

The command:

```sh
go install github.com/0mega24/golor/v2/cmd/golor@latest
```

## First use

```sh
golor convert "#ff6b35" --to oklch
golor contrast "#777777" "#ffffff" --enforce 4.5
golor palette wallpaper.png -n 6
```

## What is in it

- One `Color` type: sRGB with alpha. It reads hex and the CSS Color 4 forms: named colors, `rgb()`, `hsl()`, `hwb()`, `lab()`, `lch()`, `oklab()`, `oklch()` and `color()`.
- Conversion to HSL, HSV, CMYK, XYZ, L\*a\*b\*, LCH, OKLab, OKLCH and Display P3.
- Adjustments, blend modes, harmonies and gradients.
- WCAG 2.1 and APCA contrast, color difference, color vision deficiency.
- Palettes from images.

It works in sRGB. Colors outside sRGB are mapped or clipped into it. CMYK has no color profile.

## Documentation

- [Install](https://docs.omega24.dev/golor/install/)
- [Create and change colors](https://docs.omega24.dev/golor/colors/)
- [Convert and blend](https://docs.omega24.dev/golor/convert/)
- [Check contrast](https://docs.omega24.dev/golor/contrast/)
- [Make palettes](https://docs.omega24.dev/golor/palettes/)
- [Make gradients](https://docs.omega24.dev/golor/gradients/)
- [The golor command](https://docs.omega24.dev/golor/cli/)
- [Go API on pkg.go.dev](https://pkg.go.dev/github.com/0mega24/golor/v2)

## Build from source

```sh
git clone https://github.com/0mega24/golor
cd golor
make build cli   # ./bin/golor
make test        # tests with the race detector
make lint        # needs golangci-lint
```

See [CONTRIBUTING.md](CONTRIBUTING.md).

## License

Apache 2.0, see [LICENSE](LICENSE).
