# Implementation Plan: Photo Label Button & Dialog

**Branch**: `002-photo-label-dialog` | **Date**: 2026-03-27 | **Spec**: [spec.md](./spec.md)
**Input**: Feature specification from `/specs/002-photo-label-dialog/spec.md`

## Summary

The feature adds a transparent overlay button to the photo viewer. Clicking this button opens a dialog that displays a local `.label` file if it exists. If not, it allows fetching a description from the Google Gemini API using the `GOOGLE_API_KEY` environment variable. The fetched description is then saved to a `.label` file corresponding to the image.

## Technical Context

**Language/Version**: Go 1.22+  
**Primary Dependencies**: `fyne.io/fyne/v2`, `github.com/google/generative-ai-go/genai`, `google.golang.org/api/option`  
**Storage**: Local `.label` files (plain text, UTF-8)  
**Testing**: `go test` (unit and integration)  
**Target Platform**: Linux (Desktop)  
**Project Type**: Desktop App (Fyne)  
**Performance Goals**: Dialog opens < 250ms, API response < 5s  
**Constraints**: Requires `GOOGLE_API_KEY` env var for AI features; offline support for local labels.  
**Scale/Scope**: Single user desktop application.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

- [x] **Principle I: Self-Contained Logic** - The label loading and API fetching logic will be encapsulated in a dedicated package.
- [x] **Principle II: Simple Interfaces** - The dialog will provide a clear, minimal UI for reading and fetching labels.
- [x] **Principle III: Testability** - Business logic for file path resolution and API interaction will be testable via mocks.

## Project Structure

### Documentation (this feature)

```text
specs/002-photo-label-dialog/
├── plan.md              # This file
├── research.md          # Phase 0 output
├── data-model.md        # Phase 1 output
├── quickstart.md        # Phase 1 output
├── contracts/           # Phase 1 output
└── tasks.md             # Phase 2 output (to be created)
```

### Source Code (repository root)

```text
src/
├── app/
│   ├── window.go        # UI overlay and dialog implementation
│   └── app.go
├── loader/
│   └── loader.go        # Local file detection logic
├── internal/
│   └── gemini/
│       └── client.go    # Gemini API integration
├── main.go
└── errors/

tests/
├── integration/
└── unit/
```

**Structure Decision**: Standard Go structure with `internal/gemini` for API encapsulation and `loader` for file system operations.


## Complexity Tracking

> **Fill ONLY if Constitution Check has violations that must be justified**

| Violation | Why Needed | Simpler Alternative Rejected Because |
|-----------|------------|-------------------------------------|
| [e.g., 4th project] | [current need] | [why 3 projects insufficient] |
| [e.g., Repository pattern] | [specific problem] | [why direct DB access insufficient] |
