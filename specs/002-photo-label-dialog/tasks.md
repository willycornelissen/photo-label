# Tasks: Photo Label Button & Dialog

**Feature**: Photo Label Button & Dialog
**Plan**: [plan.md](./plan.md)
**Status**: Ready for implementation

## Implementation Strategy

We will follow an incremental delivery approach, starting with the foundational file system and API clients, followed by the core UI overlay. The implementation is split into two main user story phases:
1.  **US1 (MVP)**: Local label detection and display.
2.  **US2**: Gemini API integration for fetching missing labels.

## Dependencies

- **US1** depends on **Foundational** (Loader).
- **US2** depends on **US1** and **Foundational** (Gemini Client).

## Phase 1: Setup

- [X] T001 Initialize Go workspace and install dependencies (`fyne.io/fyne/v2`, `google.golang.org/genai`) in `go.mod`
- [X] T002 Create directory structure: `src/loader/`, `src/internal/gemini/`, `src/app/`, `tests/unit/`, `tests/integration/`

## Phase 2: Foundational

- [X] T003 [P] Implement `LabelStore` interface and `CheckLabel`, `LoadLabel` logic in `src/loader/loader.go`
- [X] T004 [P] Implement `GeminiClient` interface and `DescribeImage` using Google SDK in `src/gemini/client.go`
- [X] T005 [P] Create unit tests for label loader in `tests/unit/loader_test.go`
- [X] T006 [P] Create unit tests for Gemini client (using mocks) in `tests/unit/gemini_test.go`

## Phase 3: User Story 1 - View Existing Photo Labels (Priority: P1)

**Story Goal**: Display local `.label` file content when the overlay button is clicked.
**Independent Test**: Place a `foto.label` next to `foto.jpg`. Click the overlay button in the app. Verify the dialog shows the text from `foto.label`.

- [X] T007 [US1] Implement transparent theme override for overlay button in `src/app/window.go`
- [X] T008 [US1] Implement `container.NewStack` to add the overlay button to the photo viewer in `src/app/window.go`
- [X] T009 [US1] Implement the "Label View" dialog to display local file content in `src/app/window.go`
- [X] T010 [US1] Integrate `loader.LabelStore` into the button click handler to detect and show local labels in `src/app/window.go`

## Phase 4: User Story 2 - Fetch Label from API (Priority: P2)

**Story Goal**: Fetch a description from Gemini API if no local label exists and save it.
**Independent Test**: Open an image without a `.label` file. Click the button. Click "Load from Internet". Verify the description appears and a new `.label` file is created.

- [X] T011 [US2] Implement the "Missing Label" dialog with the "Load from Internet" button in `src/app/window.go`
- [X] T012 [US2] Implement API fetch orchestration: call Gemini, update dialog, and save result using `loader.SaveLabel` in `src/app/app.go`
- [X] T013 [US2] Add loading indicator and error handling (API down, network error) to the fetch dialog in `src/app/window.go`
- [X] T014 [US2] Create integration test for the full "Fetch and Save" flow in `tests/integration/label_fetch_test.go`

## Phase 5: Polish & Cross-Cutting Concerns

- [X] T015 Ensure the overlay button position is consistent across different window sizes in `src/app/window.go`
- [X] T016 Add logging for API errors and file system failures in `src/errors/errors.go`
- [X] T017 Final manual verification using the steps in `quickstart.md`

## Parallel Execution Examples

### Foundational Development
- Developer A: T003, T005 (Loader)
- Developer B: T004, T006 (Gemini Client)

### UI and Integration (US1 & US2)
- Developer A: T007, T008 (Overlay UI)
- Developer B: T011, T013 (Dialog UI)
