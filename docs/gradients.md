# Make gradients

Get the steps between two or more colors, in the color space you choose.

## Fixed steps

```go
import "github.com/0mega24/golor/v2/gradient"

steps := gradient.RGB(black, white, 10) // sRGB; gives []golor.Color
steps = gradient.LinearRGB(black, white, 10) // linear light
steps = gradient.HSV(red, blue, 10)
steps = gradient.HSL(red, blue, 10)
steps = gradient.OKLab(red, blue, 10) // even to the eye
steps = gradient.OKLCH(red, blue, 10) // keeps chroma
steps = gradient.LCH(red, blue, 10)
steps = gradient.LAB(red, blue, 10)

// Multi-stop
stops := []golor.Color{black, red, yellow, white}
ramp := gradient.MultiStopOKLCH(stops, 64)
```

Gradients use premultiplied alpha, so fading to transparent does not darken the color. A grey endpoint takes the other endpoint's hue, and out-of-gamut steps are gamut-mapped. The functions without options use linear progression, the shorter hue route, and equally spaced stops.

## Options, hue routes and easing

Use `Between` or `Generate` for configurable interpolation:

```go
// A longer hue route with eased progression.
longWay, err := gradient.Between(red, blue, 64, gradient.Options{
    Space:  gradient.SpaceOKLCH,
    Hue:    gradient.HueLonger,
    Easing: gradient.EaseInOut,
})
if err != nil {
    return err
}

// An explicit middle color at 30% of the ramp.
placed, err := gradient.Generate([]gradient.Stop{
    {Color: red, Position: 0},
    {Color: yellow, Position: 0.3},
    {Color: blue, Position: 1},
}, 64, gradient.Options{
    Space:     gradient.SpaceOKLCH,
    Easing:    gradient.Logarithmic(3),
    MinChroma: 0.08,
    Chroma: func(t, c float64) float64 {
        return c + 0.04*4*t*(1-t) // more in the middle
    },
})
if err != nil {
    return err
}
```

`Options.Space` supports all eight spaces (`SpaceRGB` is the zero value). Hue routes are `HueShorter`, `HueLonger`, `HueIncreasing`, and `HueDecreasing`; they affect polar spaces only. Equal hues with `HueLonger` make a full increasing turn. Easing choices include `Linear`, `EaseIn`, `EaseOut`, `EaseInOut`, `Logarithmic(strength)`, or a custom `Curve`. Positive logarithmic strength advances faster near the start; strength in (-1, 0) advances slower. Zero or invalid strength uses linear progression. Easing applies within each segment, keeping stop positions fixed.

## Rules for stops and chroma

Stop positions must be nondecreasing and within [0, 1]. Duplicate positions create hard transitions (the last stop wins at that position); outside the stops' span, the nearest color is held. `Generate` returns exactly `n` samples for nonempty stops and positive `n`, even for a single stop. It samples position 0 when `n == 1` and returns nil for no stops or `n <= 0`. Both configurable functions return errors for invalid options or positions.

`Chroma` and `MinChroma` apply only to LCH/OKLCH between stops, before gamut mapping, using the selected space's chroma units. A callback receives eased segment progress and alpha-aware interpolated chroma. The minimum applies after the callback. Exact stop colors are preserved, but gamut mapping can lower final chroma below the requested minimum. Easing changes progression along a path; use hue routes, chroma controls, or deliberate stops to change the path itself.
