# Quickstart: Photo Label Button & Dialog

## Prerequisites
- **Go 1.22+**
- **Google AI Studio API Key** (Set as `GOOGLE_API_KEY` environment variable).

## Setup
1. Clone the repository and navigate to the root directory.
2. Install dependencies:
   ```bash
   go mod tidy
   ```
3. Export your API Key:
   ```bash
   export GOOGLE_API_KEY=your_api_key_here
   ```

## Development
1. Run the application:
   ```bash
   go run src/main.go
   ```
2. Open an image in the viewer.
3. Click the transparent button overlay in the bottom corner of the image.
4. If a `.label` file exists (e.g., `image.jpg` -> `image.label`), its content will be shown.
5. If not, click "Load from Internet" to fetch the description from Gemini.

## Verification
- **Unit Tests**: Run `go test ./tests/unit/...`
- **Manual Verification**:
  - Open an image without a label.
  - Click the button, confirm "Load from Internet" is present.
  - Click "Load from Internet", verify the dialog updates with a description.
  - Check the directory for a newly created `.label` file.
