# Convert and blend

Turn a `Color` into another color space and back, or combine two colors.

## Color spaces

```go
import "github.com/0mega24/golor/v2/convert"

hsl := convert.ToHSL(c)     // also ToHSV
lab := convert.ToLAB(c)     // CIE L*a*b*, D65
lch := convert.ToLCH(c)
oklch := convert.ToOKLCH(c) // as CSS oklch(); also ToOKLab
p3 := convert.ToP3(c)       // Display P3
xyz := convert.ToXYZ(c)     // CIE XYZ, D65
cmyk := convert.ToCMYK(c)   // no color profile, no alpha

back := convert.FromLCH(lch)
back = convert.FromCMYK(cmyk)
```

An opaque 8-bit sRGB color that goes to any of these spaces and back keeps its value. `make test-full` checks all 16,777,216 of them.

## Colors outside sRGB

Some OKLCH, LAB or P3 values have no sRGB color. `FromOKLCH` clips each channel, which can change the hue. `FromOKLCHMapped` reduces the chroma instead, as CSS Color 4 does, and keeps hue and lightness close.

```go
vivid := convert.OKLCH{L: 0.7, C: 0.35, H: 150}
vivid.InGamut()                    // false
c = convert.FromOKLCHMapped(vivid) // a color inside sRGB
```

`LAB`, `LCH`, `OKLab` and `P3` have `Mapped` forms too.

## Blend modes

```go
import "github.com/0mega24/golor/v2/blend"

out := blend.Multiply(base, layer)
out = blend.Screen(base, layer)
out = blend.Overlay(base, layer)
out = blend.Mix(base, layer, 0.5) // halfway, with premultiplied alpha
```

These follow the W3C Compositing and Blending rules of CSS `mix-blend-mode`, with the alpha of both colors: `Multiply`, `Screen`, `Overlay`, `SoftLight`, `HardLight`, `ColorDodge`, `ColorBurn`, `Difference`, `Exclusion`, `Hue`, `Saturation`, `Color`, `Luminosity`.

`LinearLight`, `VividLight` and `HardMix` are extra modes that CSS does not have.
