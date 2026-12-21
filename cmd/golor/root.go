package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"math"
	"os"
	"strings"

	"github.com/spf13/cobra"
	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/tiff"
	_ "golang.org/x/image/webp"

	"github.com/0mega24/golor/v2"
	"github.com/0mega24/golor/v2/ansi"
	"github.com/0mega24/golor/v2/contrast"
	"github.com/0mega24/golor/v2/convert"
	"github.com/0mega24/golor/v2/palette"
)

type cliOptions struct {
	json bool
}

func newRootCommand(stdout, stderr io.Writer) *cobra.Command {
	opts := &cliOptions{}
	root := &cobra.Command{
		Use:           "golor",
		Short:         "Color conversion, contrast, and terminal preview tooling",
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.PersistentFlags().BoolVar(&opts.json, "json", false, "write JSON output")
	root.SetOut(stdout)
	root.SetErr(stderr)
	root.AddCommand(newConvertCommand(stdout, opts))
	root.AddCommand(newContrastCommand(stdout, opts))
	root.AddCommand(newPreviewCommand(stdout, opts))
	root.AddCommand(newPaletteCommand(stdout, opts))
	return root
}

func writeJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	return enc.Encode(v)
}

func parseColor(input, from string) (golor.Color, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return golor.Color{}, fmt.Errorf("empty color")
	}
	switch strings.ToLower(from) {
	case "", "auto":
		if c, err := golor.Hex(input); err == nil {
			return c, nil
		}
		return golor.ParseCSS(input)
	case "hex":
		return golor.Hex(input)
	case "rgb", "rgba":
		return golor.ParseRGB(input)
	case "hsl", "hsla":
		return golor.ParseHSL(input)
	case "named", "name":
		return golor.Named(input)
	case "css":
		return golor.ParseCSS(input)
	default:
		return golor.Color{}, fmt.Errorf("unknown input format %q", from)
	}
}

func readColorArg(args []string, stdin io.Reader) (string, error) {
	if len(args) > 0 {
		return args[0], nil
	}
	data, err := io.ReadAll(stdin)
	if err != nil {
		return "", err
	}
	input := strings.TrimSpace(string(data))
	if input == "" {
		return "", fmt.Errorf("missing color argument")
	}
	return input, nil
}

func newConvertCommand(stdout io.Writer, opts *cliOptions) *cobra.Command {
	var from, to string
	cmd := &cobra.Command{
		Use:   "convert [color]",
		Short: "Convert a color to another format",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			input, err := readColorArg(args, cmd.InOrStdin())
			if err != nil {
				return err
			}
			c, err := parseColor(input, from)
			if err != nil {
				return err
			}
			return printConverted(stdout, opts.json, c, to)
		},
	}
	cmd.Flags().StringVar(&from, "from", "auto", "input format: auto, hex, rgb, hsl, named, css")
	cmd.Flags().StringVar(&to, "to", "hex", "output format: hex, rgb, hsl, hsv, lab, lch, oklab, oklch, p3, xyz, cmyk")
	return cmd
}

func printConverted(w io.Writer, jsonOut bool, c golor.Color, to string) error {
	switch strings.ToLower(to) {
	case "hex":
		if jsonOut {
			return writeJSON(w, map[string]string{"hex": c.String()})
		}
		_, err := fmt.Fprintln(w, c.String())
		return err
	case "rgb", "rgba":
		if jsonOut {
			return writeJSON(w, c)
		}
		_, err := fmt.Fprintf(w, "RGB{R:%d G:%d B:%d A:%d}\n", c.R8(), c.G8(), c.B8(), c.A8())
		return err
	case "hsl":
		hsl := convert.ToHSL(c)
		if jsonOut {
			return writeJSON(w, map[string]float64{"h": hsl.H, "s": hsl.S, "l": hsl.L})
		}
		_, err := fmt.Fprintf(w, "HSL{H:%.2f S:%.4f L:%.4f}\n", hsl.H, hsl.S, hsl.L)
		return err
	case "hsv":
		hsv := convert.ToHSV(c)
		if jsonOut {
			return writeJSON(w, map[string]float64{"h": hsv.H, "s": hsv.S, "v": hsv.V})
		}
		_, err := fmt.Fprintf(w, "HSV{H:%.2f S:%.4f V:%.4f}\n", hsv.H, hsv.S, hsv.V)
		return err
	case "lab":
		lab := convert.ToLAB(c)
		if jsonOut {
			return writeJSON(w, map[string]float64{"l": lab.L, "a": lab.A, "b": lab.B})
		}
		_, err := fmt.Fprintf(w, "LAB{L:%.4f A:%.4f B:%.4f}\n", lab.L, lab.A, lab.B)
		return err
	case "lch":
		lch := convert.ToLCH(c)
		if jsonOut {
			return writeJSON(w, map[string]float64{"l": lch.L, "c": lch.C, "h": lch.H})
		}
		_, err := fmt.Fprintf(w, "LCH{L:%.4f C:%.4f H:%.2f}\n", lch.L, lch.C, lch.H)
		return err
	case "cmyk":
		cmyk := convert.ToCMYK(c)
		if jsonOut {
			return writeJSON(w, map[string]float64{"c": cmyk.C, "m": cmyk.M, "y": cmyk.Y, "k": cmyk.K})
		}
		_, err := fmt.Fprintf(w, "CMYK{C:%.4f M:%.4f Y:%.4f K:%.4f}\n", cmyk.C, cmyk.M, cmyk.Y, cmyk.K)
		return err
	case "oklab":
		o := convert.ToOKLab(c)
		if jsonOut {
			return writeJSON(w, map[string]float64{"l": o.L, "a": o.A, "b": o.B})
		}
		_, err := fmt.Fprintf(w, "OKLab{L:%.5f A:%.5f B:%.5f}\n", o.L, o.A, o.B)
		return err
	case "oklch":
		o := convert.ToOKLCH(c)
		if jsonOut {
			return writeJSON(w, map[string]float64{"l": o.L, "c": o.C, "h": o.H})
		}
		_, err := fmt.Fprintf(w, "OKLCH{L:%.5f C:%.5f H:%.2f}\n", o.L, o.C, o.H)
		return err
	case "p3", "display-p3":
		p := convert.ToP3(c)
		if jsonOut {
			return writeJSON(w, map[string]float64{"r": p.R, "g": p.G, "b": p.B})
		}
		_, err := fmt.Fprintf(w, "color(display-p3 %.5f %.5f %.5f)\n", p.R, p.G, p.B)
		return err
	case "xyz":
		x := convert.ToXYZ(c)
		if jsonOut {
			return writeJSON(w, map[string]float64{"x": x.X, "y": x.Y, "z": x.Z})
		}
		_, err := fmt.Fprintf(w, "XYZ{X:%.5f Y:%.5f Z:%.5f}\n", x.X, x.Y, x.Z)
		return err
	default:
		return fmt.Errorf("unknown output format %q", to)
	}
}

func newContrastCommand(stdout io.Writer, opts *cliOptions) *cobra.Command {
	var enforce float64
	cmd := &cobra.Command{
		Use:   "contrast <foreground> <background>",
		Short: "Calculate WCAG 2 contrast ratio and APCA lightness contrast between two colors",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			fg, err := parseColor(args[0], "auto")
			if err != nil {
				return err
			}
			bg, err := parseColor(args[1], "auto")
			if err != nil {
				return err
			}
			ratio := contrast.Ratio(fg, bg)
			result := contrastResult{
				Ratio: math.Round(ratio*100) / 100,
				AA:    ratio >= 4.5,
				AAA:   ratio >= 7.0,
				APCA:  math.Round(contrast.APCA(fg, bg)*10) / 10,
			}
			if enforce > 0 {
				adjusted, met := contrast.EnforceContrastOK(fg, bg, enforce)
				result.Adjusted = &adjusted
				result.AdjustedMeets = &met
			}
			if opts.json {
				return writeJSON(stdout, result)
			}
			if result.Adjusted != nil {
				_, err = fmt.Fprintf(stdout, "ratio %.2f AA:%t AAA:%t APCA:%.1f adjusted:%s meets:%t\n",
					result.Ratio, result.AA, result.AAA, result.APCA, result.Adjusted.String(), *result.AdjustedMeets)
				return err
			}
			_, err = fmt.Fprintf(stdout, "ratio %.2f AA:%t AAA:%t APCA:%.1f\n", result.Ratio, result.AA, result.AAA, result.APCA)
			return err
		},
	}
	cmd.Flags().Float64Var(&enforce, "enforce", 0, "print an adjusted foreground color meeting this ratio")
	return cmd
}

type contrastResult struct {
	Ratio         float64      `json:"ratio"`
	AA            bool         `json:"aa"`
	AAA           bool         `json:"aaa"`
	APCA          float64      `json:"apca"`
	Adjusted      *golor.Color `json:"adjusted,omitempty"`
	AdjustedMeets *bool        `json:"adjusted_meets,omitempty"`
}

func newPreviewCommand(stdout io.Writer, opts *cliOptions) *cobra.Command {
	var mode string
	var nearestName bool
	cmd := &cobra.Command{
		Use:   "preview <color> [color...]",
		Short: "Preview terminal color swatches",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			colors := make([]golor.Color, 0, len(args))
			for _, arg := range args {
				c, err := parseColor(arg, "auto")
				if err != nil {
					return err
				}
				colors = append(colors, c)
			}
			colorMode, err := parseColorMode(mode)
			if err != nil {
				return err
			}
			return printSwatches(stdout, opts.json, colors, colorMode, nearestName)
		},
	}
	cmd.Flags().StringVar(&mode, "color-mode", "auto", "color mode: auto, truecolor, 256")
	cmd.Flags().BoolVar(&nearestName, "nearest-name", false, "include the nearest CSS named color")
	return cmd
}

func parseColorMode(mode string) (ansi.ColorMode, error) {
	switch strings.ToLower(mode) {
	case "", "auto":
		return ansi.DetectColorMode(), nil
	case "truecolor", "24bit":
		return ansi.Truecolor, nil
	case "256", "256color":
		return ansi.Color256, nil
	default:
		return ansi.AutoColor, fmt.Errorf("unknown color mode %q", mode)
	}
}

func printSwatches(w io.Writer, jsonOut bool, colors []golor.Color, mode ansi.ColorMode, nearestName bool) error {
	if jsonOut {
		items := make([]swatchResult, len(colors))
		for i, c := range colors {
			items[i] = swatchResult{
				Hex:      c.String(),
				Color:    c,
				Index256: ansi.Nearest256(c),
			}
			if nearestName {
				name, color := golor.NearestNamed(c)
				items[i].NearestName = name
				items[i].NearestColor = &color
			}
		}
		return writeJSON(w, items)
	}
	for _, c := range colors {
		bg := ansi.Background(c)
		if mode == ansi.Color256 {
			bg = ansi.Background256(c)
		}
		label := c.String()
		if nearestName {
			name, _ := golor.NearestNamed(c)
			label += " " + name
		}
		if _, err := fmt.Fprintf(w, "%s  %s %s\n", bg, ansi.Reset, label); err != nil {
			return err
		}
	}
	return nil
}

type swatchResult struct {
	Hex          string       `json:"hex"`
	Color        golor.Color  `json:"color"`
	Index256     int          `json:"index256"`
	NearestName  string       `json:"nearestName,omitempty"`
	NearestColor *golor.Color `json:"nearestColor,omitempty"`
}

func newPaletteCommand(stdout io.Writer, opts *cliOptions) *cobra.Command {
	var n int
	var algorithm, mode string
	var nearestName bool
	cmd := &cobra.Command{
		Use:   "palette <image>",
		Short: "Extract a simple palette from an image",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if n <= 0 {
				return fmt.Errorf("n must be greater than 0")
			}
			paletteAlgorithm, err := parsePaletteAlgorithm(algorithm)
			if err != nil {
				return err
			}
			colorMode, err := parseColorMode(mode)
			if err != nil {
				return err
			}
			colors, err := extractPalette(args[0], n, paletteAlgorithm)
			if err != nil {
				return err
			}
			if opts.json {
				items := make([]swatchResult, len(colors))
				for i, c := range colors {
					items[i] = swatchResult{Hex: c.String(), Color: c, Index256: ansi.Nearest256(c)}
					if nearestName {
						name, color := golor.NearestNamed(c)
						items[i].NearestName = name
						items[i].NearestColor = &color
					}
				}
				return writeJSON(stdout, map[string]any{"algorithm": algorithm, "colors": items})
			}
			return printSwatches(stdout, false, colors, colorMode, nearestName)
		},
	}
	cmd.Flags().IntVarP(&n, "n", "n", 5, "number of colors to extract")
	cmd.Flags().StringVar(&algorithm, "algorithm", "median-cut", "palette algorithm: median-cut, kmeans, octree")
	cmd.Flags().StringVar(&mode, "color-mode", "auto", "color mode: auto, truecolor, 256")
	cmd.Flags().BoolVar(&nearestName, "nearest-name", false, "include the nearest CSS named color")
	return cmd
}

func parsePaletteAlgorithm(name string) (palette.Algorithm, error) {
	switch strings.ToLower(name) {
	case "", "default", "median-cut", "mediancut":
		return palette.MedianCut, nil
	case "kmeans", "k-means":
		return palette.KMeans, nil
	case "octree":
		return palette.Octree, nil
	default:
		return palette.MedianCut, fmt.Errorf("unknown palette algorithm %q", name)
	}
}

func extractPalette(path string, n int, algorithm palette.Algorithm) ([]golor.Color, error) {
	file, err := os.Open(path) // #nosec G304 -- CLI intentionally reads the user-supplied image path.
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = file.Close()
	}()

	img, _, err := image.Decode(file)
	if errors.Is(err, image.ErrFormat) {
		return nil, errors.New("unsupported image format (golor reads JPEG, PNG, GIF, WebP, BMP and TIFF)")
	}
	if err != nil {
		return nil, err
	}
	return palette.Extract(img, n, palette.WithAlgorithm(algorithm)), nil
}
