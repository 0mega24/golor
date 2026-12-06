package palette_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/0mega24/golor/v2"
	"github.com/0mega24/golor/v2/palette"
	"github.com/stretchr/testify/require"
)

func TestExtractWeighted(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 4, 1))
	for x := 0; x < 3; x++ {
		img.SetNRGBA(x, 0, color.NRGBA{R: 255, A: 255})
	}
	img.SetNRGBA(3, 0, color.NRGBA{B: 255, A: 255})
	transparent := image.NewNRGBA(img.Bounds())
	reduced := image.NewNRGBA(img.Bounds())
	for x := 0; x < 3; x++ {
		reduced.SetNRGBA(x, 0, color.NRGBA{B: uint8(255 - x%2), A: 255})
	}
	reduced.SetNRGBA(3, 0, color.NRGBA{R: 255, A: 255})
	for _, a := range algorithms {
		t.Run(a.name, func(t *testing.T) {
			opts := []palette.Option{palette.WithAlgorithm(a.algo)}
			got := palette.ExtractWeighted(img, 2, opts...)
			require.Equal(t, []palette.Swatch{
				{Color: golor.RGB(255, 0, 0), Weight: 0.75},
				{Color: golor.RGB(0, 0, 255), Weight: 0.25},
			}, got)
			require.Nil(t, palette.ExtractWeighted(transparent, 2, opts...))
			require.Nil(t, palette.ExtractWeighted(nil, 2, opts...))
			require.Nil(t, palette.ExtractWeighted(img, 0, opts...))
			require.Nil(t, palette.ExtractWeighted(img, -1, opts...))
			require.Nil(t, palette.ExtractWeighted(image.NewNRGBA(image.Rectangle{}), 2, opts...))
			for _, source := range []image.Image{img, reduced} {
				got := palette.ExtractWeighted(source, 2, opts...)
				require.Len(t, got, 2)
				require.Equal(t, 0.75, got[0].Weight)
				require.Equal(t, 0.25, got[1].Weight)
			}

			for _, n := range []int{1, 2, 5} {
				got := palette.ExtractWeighted(img, n, opts...)
				colors := palette.Extract(img, n, opts...)
				require.Len(t, got, len(colors))
				var total float64
				for i, s := range got {
					require.Equal(t, colors[i], s.Color)
					require.GreaterOrEqual(t, s.Weight, 0.0)
					require.LessOrEqual(t, s.Weight, 1.0)
					total += s.Weight
				}
				require.InDelta(t, 1, total, 1e-9)
			}
		})
	}
}

func TestExtractWeightedCountedPixels(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 5, 1))
	for x := 0; x < 3; x++ {
		img.SetNRGBA(x, 0, color.NRGBA{R: 255, A: 255})
	}
	img.SetNRGBA(3, 0, color.NRGBA{B: 255, A: 100})
	for _, a := range algorithms {
		t.Run(a.name, func(t *testing.T) {
			for _, tc := range []struct {
				name     string
				minAlpha uint8
				weights  []float64
			}{
				{"default", 1, []float64{0.75, 0.25}},
				{"opaque-only", 255, []float64{1}},
				{"include-transparent", 0, []float64{0.6, 0.2, 0.2}},
			} {
				t.Run(tc.name, func(t *testing.T) {
					got := palette.ExtractWeighted(img, 5, palette.WithAlgorithm(a.algo), palette.WithMinAlpha(tc.minAlpha))
					require.Len(t, got, len(tc.weights))
					for i, s := range got {
						require.Equal(t, tc.weights[i], s.Weight)
					}
				})
			}
		})
	}
}

func TestExtractWeightedReduction(t *testing.T) {
	for _, a := range algorithms {
		t.Run(a.name, func(t *testing.T) {
			// More than 1<<14 distinct colors also exercises the KMeans binning path.
			img := noise(256, 256)
			opts := []palette.Option{palette.WithAlgorithm(a.algo)}
			got := palette.ExtractWeighted(img, 8, opts...)
			colors := palette.Extract(img, 8, opts...)
			require.Len(t, got, 8)
			var total float64
			for i, s := range got {
				require.Equal(t, colors[i], s.Color)
				require.Greater(t, s.Weight, 0.0)
				require.LessOrEqual(t, s.Weight, 1.0)
				if i > 0 {
					require.GreaterOrEqual(t, got[i-1].Weight, s.Weight)
				}
				total += s.Weight
			}
			require.InDelta(t, 1, total, 1e-9)
		})
	}
}
