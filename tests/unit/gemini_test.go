package gemini_test

import (
	"context"
	"testing"

	"photo-viewer/src/gemini"
)

// MockGeminiClient implements gemini.GeminiClient for testing purposes.
type MockGeminiClient struct {
	DescribeImageFunc func(ctx context.Context, imageBytes []byte, mimeType string) (string, error)
}

// DescribeImage calls the mocked DescribeImageFunc.
func (m *MockGeminiClient) DescribeImage(ctx context.Context, imageBytes []byte, mimeType string) (string, error) {
	if m.DescribeImageFunc != nil {
		return m.DescribeImageFunc(ctx, imageBytes, mimeType)
	}
	return "Default mock description", nil
}

func TestGeminiClientInterface(t *testing.T) {
	// Verify that MockGeminiClient implements the interface
	var _ gemini.GeminiClient = (*MockGeminiClient)(nil)

	mock := &MockGeminiClient{
		DescribeImageFunc: func(ctx context.Context, imageBytes []byte, mimeType string) (string, error) {
			return "This is a detailed description of the photo.", nil
		},
	}

	ctx := context.Background()
	description, err := mock.DescribeImage(ctx, []byte("fake-image-data"), "image/jpeg")
	if err != nil {
		t.Fatalf("DescribeImage failed: %v", err)
	}

	expected := "This is a detailed description of the photo."
	if description != expected {
		t.Errorf("Expected %q, got %q", expected, description)
	}
}
