package integration

import (
	"context"
	"os"
	"testing"

	"photo-viewer/src/gemini"
	"photo-viewer/src/loader"
)

// MockGeminiClient implements gemini.GeminiClient for integration testing.
type MockGeminiClient struct{}

func (m *MockGeminiClient) DescribeImage(ctx context.Context, imageBytes []byte, mimeType string) (string, error) {
	return "Integrated description from mock", nil
}

func TestFetchAndSaveFlow(t *testing.T) {
	store := loader.NewFileLabelStore()
	photoPath := "integration_test.jpg"
	labelPath := "integration_test.label"

	// Ensure clean state
	os.Remove(photoPath)
	os.Remove(labelPath)

	// Create a dummy photo file
	err := os.WriteFile(photoPath, []byte("dummy-image-data"), 0644)
	if err != nil {
		t.Fatalf("Failed to create dummy photo: %v", err)
	}
	defer os.Remove(photoPath)
	defer os.Remove(labelPath)

	// Simulate the fetch and save logic
	ctx := context.Background()
	var client gemini.GeminiClient = &MockGeminiClient{}

	// 1. Load image bytes (as in fetchAndSaveLabel)
	imgBytes, err := os.ReadFile(photoPath)
	if err != nil {
		t.Fatalf("Failed to read photo: %v", err)
	}

	// 2. Fetch description
	description, err := client.DescribeImage(ctx, imgBytes, "image/jpeg")
	if err != nil {
		t.Fatalf("Failed to fetch description: %v", err)
	}

	// 3. Save label
	err = store.SaveLabel(photoPath, description)
	if err != nil {
		t.Fatalf("Failed to save label: %v", err)
	}

	// 4. Verify the result
	exists, err := store.CheckLabel(photoPath)
	if err != nil {
		t.Fatalf("CheckLabel failed: %v", err)
	}
	if !exists {
		t.Fatal("Expected label file to exist")
	}

	content, err := store.LoadLabel(photoPath)
	if err != nil {
		t.Fatalf("LoadLabel failed: %v", err)
	}
	if content != "Integrated description from mock" {
		t.Errorf("Expected content %q, got %q", "Integrated description from mock", content)
	}
}
