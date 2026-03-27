package gemini

import (
	"context"
	"fmt"

	"google.golang.org/genai"
)

// GeminiClient defines the interface for interacting with the Gemini API.
type GeminiClient interface {
	DescribeImage(ctx context.Context, imageBytes []byte, mimeType string) (string, error)
}

// GoogleGeminiClient implements GeminiClient using the official Google SDK.
type GoogleGeminiClient struct {
	client *genai.Client
	model  string
}

// NewGoogleGeminiClient creates a new GoogleGeminiClient.
func NewGoogleGeminiClient(ctx context.Context, apiKey string) (*GoogleGeminiClient, error) {
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  apiKey,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		return nil, err
	}
	return &GoogleGeminiClient{
		client: client,
		model:  "gemini-2.5-flash",
	}, nil
}

// DescribeImage sends an image to Gemini and returns a text description.
func (c *GoogleGeminiClient) DescribeImage(ctx context.Context, imageBytes []byte, mimeType string) (string, error) {
	contents := []*genai.Content{
		{
			Parts: []*genai.Part{
				{
					InlineData: &genai.Blob{
						MIMEType: mimeType,
						Data:     imageBytes,
					},
				},
				{Text: "Descreva esta imagem em detalhes, em português."},
			},
		},
	}

	resp, err := c.client.Models.GenerateContent(ctx, c.model, contents, nil)
	if err != nil {
		return "", err
	}

	if len(resp.Candidates) == 0 {
		return "", fmt.Errorf("no candidates in response")
	}

	var description string
	for _, part := range resp.Candidates[0].Content.Parts {
		description += part.Text
	}

	if description == "" {
		return "", fmt.Errorf("empty description in response")
	}

	return description, nil
}
