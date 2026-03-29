# Data Model: Update Gemini API Prompt

## Summary

This feature involves a simple change to a string constant. There are no changes to the application's data structures or external data models.

## Entities

### Gemini Request Payload

While not a persisted entity, the prompt is a key part of the request sent to the Gemini API.

- **Prompt Text**: "Fale sobre esta imagem" (updated)
- **Image Data**: Byte array of the image (unchanged)
- **MIME Type**: String representing the image format (unchanged)

## Validation Rules

- **Prompt Consistency**: Every request for image description MUST use the new prompt text.
