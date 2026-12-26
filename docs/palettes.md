# Make palettes

Take the main colors of a picture, or build a scheme from one color.

## From an image

```go
import "github.com/0mega24/golor/v2/palette"

colors := palette.Extract(img, 6) // median cut
colors = palette.Extract(img, 6, palette.WithAlgorithm(palette.Octree))
colors = palette.Extract(img, 6,
    palette.WithAlgorithm(palette.KMeans),
    palette.WithSeed(42))

for _, s := range palette.ExtractWeighted(img, 6) {
    fmt.Println(s.Color, s.Weight) // the share of the counted pixels
}
```

You get at most `n` colors, the most frequent first. The same input gives the same result. K-means clusters in OKLab and takes a seed. Fully transparent pixels are skipped; `palette.WithMinAlpha` changes that limit.

`img` is any `image.Image`. Import the decoder for your file format, for example `_ "image/png"`.

## From one color

```go
import "github.com/0mega24/golor/v2/harmony"

pair := harmony.Complementary(c)       // [2]Color
triad := harmony.Triadic(c)            // [3]Color
quad := harmony.Tetradic(c)            // [4]Color
analog := harmony.Analogous(c, 30)     // [3]Color, 30 degrees to each side
split := harmony.SplitComplementary(c) // [3]Color
shades := harmony.Expand(c, 5)         // []Color, from dark to light
```

The forms that end in `OKLCH` rotate the hue in OKLCH, which keeps lightness and chroma closer to even across the scheme:

```go
triad = harmony.TriadicOKLCH(c)
shades = harmony.ExpandOKLCH(c, 5)
```
