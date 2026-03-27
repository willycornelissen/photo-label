# Internal Contracts: Photo Label Loader & Gemini API

## Label Loader Contract

**Package**: `loader`

### `interface LabelStore`
- **`CheckLabel(photoPath string) (bool, error)`**: Returns true if a `.label` file exists for the given photo path.
- **`LoadLabel(photoPath string) (string, error)`**: Reads the content of the `.label` file.
- **`SaveLabel(photoPath string, content string) error`**: Saves the content to the `.label` file.

## Gemini API Client Contract

**Package**: `internal/gemini`

### `interface GeminiClient`
- **`DescribeImage(ctx context.Context, imageBytes []byte) (string, error)`**: Sends image bytes to Gemini API and returns the textual description.

## Environment Variables
- **`GOOGLE_API_KEY`**: REQUIRED. The Google AI Studio API key used to authenticate Gemini API requests.
