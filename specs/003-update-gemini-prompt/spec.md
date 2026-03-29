# Feature Specification: Update Gemini API Prompt

**Feature Branch**: `003-update-gemini-prompt`  
**Created**: 2026-03-28  
**Status**: Draft  
**Input**: User description: "Mude o prompt que está sendo submetido a API do Google para \"Fale sobre esta imagem\""

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Simplified Prompt for Image Description (Priority: P1)

As a user, I want the application to use a simpler prompt when asking the AI to describe an image, so that the descriptions are more concise and direct.

**Why this priority**: High priority as it directly affects the core functionality of fetching image labels and follows a specific user request for better interaction with the AI.

**Independent Test**: Can be tested by triggering the "Load from Internet" action in the photo label dialog and verifying the generated description.

**Acceptance Scenarios**:

1. **Given** the application is integrated with the Gemini API, **When** the user requests an image description from the internet, **Then** the application MUST send the exact prompt "Fale sobre esta imagem" to the Gemini API.
2. **Given** the new prompt is sent, **When** the Gemini API responds, **Then** the application MUST correctly display the returned description in the dialog.

---

### Edge Cases

- **What happens when the API response is empty?**: The system should handle empty responses gracefully as it currently does.
- **How does the system handle language changes?**: The new prompt is in Portuguese; the AI's response language might change based on this shorter prompt compared to the previous one which explicitly asked for Portuguese.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The system MUST update the Gemini API request payload to use the text "Fale sobre esta imagem" as the instruction.
- **FR-002**: The system MUST replace any previous prompt used for image description instructions with the new text.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: 100% of the API requests initiated by the application for image description MUST contain the exact string "Fale sobre esta imagem".
- **SC-002**: The application successfully receives and displays descriptions from the Gemini API using the new prompt.

## Assumptions

- The change is limited to the string constant used in the API call.
- The Gemini API will continue to respond in Portuguese or a suitable language given the Portuguese prompt.
- No changes are needed to the UI or other parts of the application logic.
