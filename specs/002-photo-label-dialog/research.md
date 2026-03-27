# Research: Photo Label Button & Dialog

## UI Overlay in Fyne

**Decision**: Use `container.NewStack` to overlay a button on the image.
**Rationale**: Fyne's `Stack` container allows placing widgets on top of each other. The image will be the base layer, and the button will be the top layer.
**Implementation Detail**: To achieve a "transparent image" button:
- Use `widget.NewButtonWithIcon` with a transparent PNG icon.
- Apply a `container.NewThemeOverride` to make the button's background and borders transparent.
- Position the button using a `container.NewBorder` or `container.NewPadded` inside the stack.

## Google Gemini API Integration

**Decision**: Use `google.golang.org/genai` SDK.
**Rationale**: This is the modern, recommended SDK for Gemini 2.0+ features and provides a simpler interface for multimodal tasks (image + text).
**Implementation Detail**:
- **Auth**: Initialize the client using `os.Getenv("GOOGLE_API_KEY")`.
- **Model**: Use `gemini-1.5-flash` for high performance and low latency.
- **Request**: Send the image bytes as `InlineData` with the prompt: "Describe this image in detail."
- **Response**: Extract text from the response candidates and parts.

## File System Operations

**Decision**: Standard `os` and `path/filepath` packages.
**Rationale**: Native Go packages are sufficient for file existence checks and text file writing.
**Implementation Detail**:
- **Path Resolution**: Use `strings.TrimSuffix(photoPath, filepath.Ext(photoPath)) + ".label"` to determine the label path.
- **Writing**: Use `os.WriteFile` with `0644` permissions.

## Alternatives Considered

- **Custom Tappable Widget**: Rejected in favor of a standard button with a custom theme for better accessibility and built-in hover/press states.
- **Older Gemini SDK**: Rejected as the new unified SDK is more future-proof.
