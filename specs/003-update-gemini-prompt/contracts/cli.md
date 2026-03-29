# Internal Contracts: Gemini API Client Prompt

## Gemini API Client Contract Update

**Interface**: `GeminiClient`  
**Method**: `DescribeImage(ctx context.Context, imageBytes []byte, mimeType string) (string, error)`

### Update to Instruction

The `DescribeImage` method is now contracted to send the specific instruction text "Fale sobre esta imagem" to the Gemini API alongside the image data.

**Request Payload Contract**:
- Instruction: "Fale sobre esta imagem"
- Content Type: Multimodal (image/blob + text)
- Model: gemini-2.5-flash (as currently used)
