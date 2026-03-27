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

func TestFileLabelStore(t *testing.T) {
	store := loader.NewFileLabelStore()
	photoPath := "test_photo.jpg"
	labelPath := "test_photo.label"
	content := "This is a test label"

	// Ensure label doesn't exist
	os.Remove(labelPath)

	// Test CheckLabel (false)
	exists, err := store.CheckLabel(photoPath)
	if err != nil {
		t.Fatalf("CheckLabel failed: %v", err)
	}
	if exists {
		t.Error("Expected CheckLabel to return false")
	}

	// Test SaveLabel
	err = store.SaveLabel(photoPath, content)
	if err != nil {
		t.Fatalf("SaveLabel failed: %v", err)
	}
	defer os.Remove(labelPath)

	// Test CheckLabel (true)
	exists, err = store.CheckLabel(photoPath)
	if err != nil {
		t.Fatalf("CheckLabel failed: %v", err)
	}
	if !exists {
		t.Error("Expected CheckLabel to return true")
	}

	// Test LoadLabel
	loadedContent, err := store.LoadLabel(photoPath)
	if err != nil {
		t.Fatalf("LoadLabel failed: %v", err)
	}
	if loadedContent != content {
		t.Errorf("Expected content %q, got %q", content, loadedContent)
	}
}
