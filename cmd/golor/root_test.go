package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestConvertHSL(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if err := execute(&stdout, &stderr, []string{"convert", "#ff6b35", "--to", "hsl"}); err != nil {
		t.Fatalf("execute() error = %v, stderr = %s", err, stderr.String())
	}
	out := stdout.String()
	if !strings.Contains(out, "HSL{H:16.") {
		t.Fatalf("convert output = %q", out)
	}
}

func TestConvertJSON(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if err := execute(&stdout, &stderr, []string{"--json", "convert", "#ff6b35", "--to", "cmyk"}); err != nil {
		t.Fatalf("execute() error = %v, stderr = %s", err, stderr.String())
	}
	var got map[string]float64
	if err := json.Unmarshal(stdout.Bytes(), &got); err != nil {
		t.Fatalf("json.Unmarshal() error = %v; output = %s", err, stdout.String())
	}
	if _, ok := got["c"]; !ok {
		t.Fatalf("expected lowercase cmyk JSON keys, got %v", got)
	}
}

func TestContrastJSON(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if err := execute(&stdout, &stderr, []string{"contrast", "#ffffff", "#000000", "--json"}); err != nil {
		t.Fatalf("execute() error = %v, stderr = %s", err, stderr.String())
	}
	var got struct {
		Ratio float64 `json:"ratio"`
		AA    bool    `json:"aa"`
		AAA   bool    `json:"aaa"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &got); err != nil {
		t.Fatalf("json.Unmarshal() error = %v; output = %s", err, stdout.String())
	}
	if got.Ratio != 21 || !got.AA || !got.AAA {
		t.Fatalf("contrast JSON = %+v", got)
	}
}

func TestPreviewColorModes(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if err := execute(&stdout, &stderr, []string{"preview", "#ff0000", "--color-mode", "truecolor"}); err != nil {
		t.Fatalf("execute() error = %v, stderr = %s", err, stderr.String())
	}
	if !strings.Contains(stdout.String(), "\x1b[48;2;255;0;0m") {
		t.Fatalf("truecolor preview output = %q", stdout.String())
	}
	if strings.Contains(stdout.String(), "red") {
		t.Fatalf("truecolor preview should not include nearest CSS name by default, output = %q", stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	if err := execute(&stdout, &stderr, []string{"preview", "#ff0000", "--color-mode", "256"}); err != nil {
		t.Fatalf("execute() error = %v, stderr = %s", err, stderr.String())
	}
	if !strings.Contains(stdout.String(), "\x1b[48;5;196m") {
		t.Fatalf("256 preview output = %q", stdout.String())
	}
}

func TestPreviewJSONIncludesNearestName(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if err := execute(&stdout, &stderr, []string{"--json", "preview", "#ff6347", "--nearest-name"}); err != nil {
		t.Fatalf("execute() error = %v, stderr = %s", err, stderr.String())
	}
	var got []struct {
		NearestName string `json:"nearestName"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &got); err != nil {
		t.Fatalf("json.Unmarshal() error = %v; output = %s", err, stdout.String())
	}
	if len(got) != 1 || got[0].NearestName != "tomato" {
		t.Fatalf("preview JSON = %+v", got)
	}
}

func TestPreviewNearestNameOption(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if err := execute(&stdout, &stderr, []string{"preview", "#ff6347", "--nearest-name"}); err != nil {
		t.Fatalf("execute() error = %v, stderr = %s", err, stderr.String())
	}
	if !strings.Contains(stdout.String(), "tomato") {
		t.Fatalf("preview output should include nearest CSS name, output = %q", stdout.String())
	}
}

func TestPaletteMissingFileJSONError(t *testing.T) {
	var stdout, stderr bytes.Buffer
	err := execute(&stdout, &stderr, []string{"--json", "palette", "missing.png", "-n", "5"})
	if err == nil {
		t.Fatal("expected missing file error")
	}
	var got map[string]string
	if jsonErr := json.Unmarshal(stderr.Bytes(), &got); jsonErr != nil {
		t.Fatalf("json.Unmarshal() error = %v; stderr = %s", jsonErr, stderr.String())
	}
	if got["error"] == "" {
		t.Fatalf("expected structured error, got %v", got)
	}
}

func TestConvertModernSpacesAndContrastAPCA(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if err := execute(&stdout, &stderr, []string{"--json", "convert", "#ff0000", "--to", "oklch"}); err != nil {
		t.Fatalf("execute() error = %v", err)
	}
	var lch map[string]float64
	if err := json.Unmarshal(stdout.Bytes(), &lch); err != nil || lch["h"] < 29 || lch["h"] > 30 {
		t.Fatalf("oklch JSON = %s (%v)", stdout.String(), err)
	}
	for _, to := range []string{"oklab", "p3", "xyz"} {
		stdout.Reset()
		if err := execute(&stdout, &stderr, []string{"convert", "#ff0000", "--to", to}); err != nil || stdout.Len() == 0 {
			t.Fatalf("convert --to %s: %v", to, err)
		}
	}
	stdout.Reset()
	if err := execute(&stdout, &stderr, []string{"--json", "contrast", "#888888", "#ffffff", "--enforce", "7"}); err != nil {
		t.Fatalf("execute() error = %v", err)
	}
	var res struct {
		APCA          float64 `json:"apca"`
		AdjustedMeets *bool   `json:"adjusted_meets"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &res); err != nil || res.APCA < 63 || res.APCA > 63.2 || res.AdjustedMeets == nil || !*res.AdjustedMeets {
		t.Fatalf("contrast JSON = %s (%v)", stdout.String(), err)
	}
}

func TestPaletteImageFormats(t *testing.T) {
	for _, name := range []string{"forest.webp", "lossless.webp", "forest.bmp", "forest.tiff", "webp-named.jpg"} {
		t.Run(name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if err := execute(&stdout, &stderr, []string{"--json", "palette", "testdata/" + name, "-n", "2"}); err != nil {
				t.Fatalf("execute() error = %v, stderr = %s", err, stderr.String())
			}
		})
	}
}
