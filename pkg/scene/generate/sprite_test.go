package generate

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSpriteVTTOffset(t *testing.T) {
	dir := t.TempDir()
	spritePath := filepath.Join(dir, "sprite.png")
	spriteFile, err := os.Create(spritePath)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(spriteFile, image.NewRGBA(image.Rect(0, 0, 1, 1))); err != nil {
		t.Fatal(err)
	}
	if err := spriteFile.Close(); err != nil {
		t.Fatal(err)
	}

	output := filepath.Join(dir, "sprite.vtt")
	generateVTT := (Generator{}).spriteVTT(spritePath, 5, 1, 12)
	if err := generateVTT(nil, output); err != nil {
		t.Fatal(err)
	}

	content, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(content), "00:00:12.000 --> 00:00:17.000") {
		t.Errorf("VTT does not include the scene offset: %s", content)
	}
}
