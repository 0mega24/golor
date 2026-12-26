# Check contrast

Find out if text can be read on a background, fix a color that fails, and check that colors stay apart.

## Contrast ratio

```go
import "github.com/0mega24/golor/v2/contrast"

r := contrast.Ratio(fg, bg)       // WCAG 2.1, from 1 to 21
ok := contrast.Meets(fg, bg, 4.5) // the AA level for normal text

fixed, ok := contrast.EnforceContrastOK(fg, bg, 4.5)
```

`EnforceContrastOK` moves `fg` toward black or white, whichever result is closer to it, until the pair meets the ratio. `ok` is false if neither direction can reach it.

`APCA` is the lightness contrast (Lc) proposed for WCAG 3. It is positive for dark text and negative for light text.

```go
lc := contrast.APCA(text, bg) // 63.1 for #888888 on white
```

A color with alpha is first composited: the background over white, then the text over that.

## Color difference

```go
import "github.com/0mega24/golor/v2/deltae"

d76 := deltae.DeltaE76(c1, c2)     // CIE 1976, fast
d2000 := deltae.DeltaE2000(c1, c2) // CIEDE2000, closer to the eye
dok := deltae.DeltaEOK(c1, c2)     // OKLab distance; about 0.02 is just visible

colors = deltae.EnsureDistinct(colors, 10.0)
```

`EnsureDistinct` returns a copy in which later colors are moved until each pair is at least that far apart (ΔE76). If the spacing cannot be reached, you get the best it found.

## Color vision deficiency

```go
import "github.com/0mega24/golor/v2/colorblind"

sim := colorblind.Simulate(c, colorblind.Deuteranopia) // also Protanopia, Tritanopia
safe := colorblind.AccessiblePalette(colors, colorblind.Deuteranopia)
```

`AccessiblePalette` turns the hue of colors that look alike under that deficiency. Earlier colors keep priority. The search has a limit, so a hard palette gets a best effort and not an error.
