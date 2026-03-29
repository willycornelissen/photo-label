# Implementation Plan: Update Gemini API Prompt

**Branch**: `003-update-gemini-prompt` | **Date**: 2026-03-28 | **Spec**: `/specs/003-update-gemini-prompt/spec.md`
**Input**: Feature specification from `/specs/003-update-gemini-prompt/spec.md`

## Summary

This feature involves updating the text prompt sent to the Google Gemini API in `src/gemini/client.go` to use a simpler, more direct instruction: "Fale sobre esta imagem". The change is focused on improving the user experience by using a simpler prompt that is still effective for image description tasks.

## Technical Context

**Language/Version**: Go 1.22+  
**Primary Dependencies**: `github.com/google/generative-ai-go/genai`, `fyne.io/fyne/v2`  
**Storage**: Local `.label` files  
**Testing**: `go test` (unit and integration tests)  
**Target Platform**: Linux  
**Project Type**: Desktop application (Go/Fyne)  
**Performance Goals**: Low-latency responses from Gemini API  
**Constraints**: Requires `GOOGLE_API_KEY` environment variable  
**Scale/Scope**: Single string constant change in the API client  

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

- **Library-First**: Not applicable for this small string change.
- **CLI Interface**: The core functionality is triggered from the GUI, but Gemini API integration is modular.
- **Test-First**: I'll ensure integration and unit tests are working before and after the change.
- **Integration Testing**: Existing integration tests will be run to verify the overall flow.

## Project Structure

### Documentation (this feature)

```text
specs/003-update-gemini-prompt/
├── plan.md              # This file
├── research.md          # Phase 0 output
├── data-model.md        # Phase 1 output
├── quickstart.md        # Phase 1 output
├── contracts/           # Phase 1 output
│   └── cli.md
└── tasks.md             # To be created
```

### Source Code (repository root)

```text
src/
├── app/
│   └── window.go       # GUI logic (unchanged)
├── gemini/
│   └── client.go       # Gemini API client (prompt update here)
└── loader/
    └── loader.go       # File system operations (unchanged)

tests/
├── integration/
│   └── label_fetch_test.go # Integration tests
└── unit/
    └── gemini_test.go      # Unit tests (Mock)
```

**Structure Decision**: Standard Go structure for this project is maintained.
