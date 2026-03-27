package loader_test

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"testing"

	"photo-viewer/src/loader"
)

func TestLoadImage(t *testing.T) {
	// Create a temporary PNG file for testing
	tmpFile := "test_image.png"
	img := image.NewRGBA(image.Rect(0, 0, 10, 10))
	for x := 0; x < 10; x++ {
		for y := 0; y < 10; y++ {
			img.Set(x, y, color.RGBA{255, 0, 0, 255})
		}
	}

	file, err := os.Create(tmpFile)
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpFile)
	defer file.Close()

	if err := png.Encode(file, img); err != nil {
		t.Fatal(err)
	}

	// Test loading the image
	loadedImg, format, err := loader.LoadImage(tmpFile)
	if err != nil {
		t.Errorf("LoadImage failed: %v", err)
	}

	if format != "png" {
		t.Errorf("Expected format png, got %s", format)
	}

	if loadedImg.Bounds().Dx() != 10 || loadedImg.Bounds().Dy() != 10 {
		t.Errorf("Expected dimensions 10x10, got %dx%d", loadedImg.Bounds().Dx(), loadedImg.Bounds().Dy())
	}
}
