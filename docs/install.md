# Install

Add the library to a Go project, or install the `golor` command. Both need Go 1.26.1 or later.

## Library

```sh
go get github.com/0mega24/golor/v2
```

## Command

```sh
go install github.com/0mega24/golor/v2/cmd/golor@latest
golor preview tomato
```

`go install` puts the binary in `$(go env GOPATH)/bin`, or in `$GOBIN` if you set it. To build from a clone instead:

```sh
make build cli
./bin/golor --help
```

## Packages

golor has one `Color` type (sRGB with alpha, channels from 0 to 1) and small packages around it.

| Package | What it does |
|---|---|
| `golor` | The type, constructors, hex and CSS parsing, JSON, `image/color` |
| [`convert`](convert.md) | HSL, HSV, CMYK, XYZ, L\*a\*b\*, LCH, OKLab, OKLCH, Display P3 |
| [`adjust`](colors.md) | Lighten, darken, saturate, turn the hue, warm, cool, tint, shade |
| [`transform`](colors.md) | The same changes as a chain |
| [`blend`](convert.md) | Blend modes and linear mixing |
| [`contrast`](contrast.md) | WCAG 2.1 contrast ratio, APCA, and fixing a color that fails |
| [`deltae`](contrast.md) | How different two colors look |
| [`colorblind`](contrast.md) | Color vision deficiency |
| [`harmony`](palettes.md) | Complementary, triadic, tetradic and other schemes |
| [`palette`](palettes.md) | Main colors of an image |
| [`gradient`](gradients.md) | Steps between colors |
| `ansi` | Terminal escape codes for a color |
