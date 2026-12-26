# Create and change colors

Make a `Color` from numbers, hex or CSS text, print it, and derive other colors from it.

## Create

```go
import "github.com/0mega24/golor/v2"

a := golor.RGB(255, 107, 53)            // 8-bit channels
b := golor.RGBA(255, 107, 53, 128)      // with alpha
c := golor.RGBf(1.0, 0.42, 0.21)        // channels from 0 to 1
d, err := golor.Hex("#ff6b35")          // hex; the # is optional
e, err := golor.ParseCSS("hsl(9 100% 60% / 80%)")
f, err := golor.Named("tomato")         // a CSS named color

fmt.Println(a) // #ff6b35
```

An opaque color prints as `#rrggbb`, any other color as `#rrggbbaa`. In JSON a `Color` is four 8-bit channels: `{"r":255,"g":107,"b":53,"a":255}`.

`ParseCSS` reads:

- hex (`#rgb`, `#rgba`, `#rrggbb`, `#rrggbbaa`), named colors and `transparent`
- `rgb()`, `rgba()`, `hsl()`, `hsla()`, `hwb()`
- `lab()`, `lch()`, `oklab()`, `oklch()`
- `color()` with `srgb`, `srgb-linear`, `display-p3`, `xyz`, `xyz-d65` or `xyz-d50`

A color that depends on its context, such as `currentcolor`, is an error. A color outside sRGB is mapped into it.

## Adjust

```go
import "github.com/0mega24/golor/v2/adjust"

lighter := adjust.Lighten(c, 0.1)
darker := adjust.Darken(c, 0.1)
vivid := adjust.Saturate(c, 0.2)
muted := adjust.Desaturate(c, 0.2)
turned := adjust.ShiftHue(c, 30) // degrees
warmer := adjust.Warm(c, 0.3)    // hue toward orange
cooler := adjust.Cool(c, 0.3)    // hue toward blue
tinted := adjust.Tint(c, 0.2)    // toward white
shaded := adjust.Shade(c, 0.2)   // toward black
```

`Lighten`, `Saturate` and the other HSL changes add the amount to a value from 0 to 1. The OKLCH forms look more even from hue to hue, and map the result into sRGB instead of clipping it:

```go
lighter = adjust.LightenOKLCH(c, 0.1)
vivid = adjust.SaturateOKLCH(c, 0.1)
turned = adjust.ShiftHueOKLCH(c, 30)
```

## Chain

```go
import "github.com/0mega24/golor/v2/transform"

result := transform.From(c).
    Lighten(0.1).
    Saturate(0.2).
    Warm(0.15).
    Color()
```

A chain method changes the chain itself. Use `Clone` to branch:

```go
base := transform.From(c)
light := base.Clone().LightenOKLCH(0.2).Color()
dark := base.Clone().DarkenOKLCH(0.2).Color()
```

## Images

`Color` satisfies `image/color.Color`, so you can set it in an image. `ImagePixels` reads an image into a slice and `NewNRGBA` makes an image from one.

```go
img := image.NewNRGBA(image.Rect(0, 0, 2, 1))
img.Set(0, 0, golor.RGBA(255, 0, 0, 128))

pixels := golor.ImagePixels(img)
out := golor.NewNRGBA(2, 1, pixels)
```
