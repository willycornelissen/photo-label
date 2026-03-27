# Tasks: Image Viewer Application

**Input**: Design documents from `/specs/001-photo-viewer/`
**Prerequisites**: plan.md (required), spec.md (required for user stories), research.md, data-model.md, contracts/

**Tests**: Testing requested via spec.md "User Scenarios & Testing" section.

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3)
- Include exact file paths in descriptions

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Project initialization and basic structure

- [x] T001 Create project structure per implementation plan (src/app, src/internal/loader, scripts, tests)
- [x] T002 Initialize Go module and install dependencies (`fyne.io/fyne/v2`, `golang.org/x/image`)
- [x] T003 [P] Configure `go fmt` and `go vet` in CI/Git hooks

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core infrastructure that MUST be complete before ANY user story can be implemented

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [x] T004 Implement image loader logic with format registration (JPEG, PNG, GIF, BMP, WebP) in `src/loader/loader.go`
- [x] T005 [P] Create basic error handling types and user-friendly message helpers in `src/internal/errors/errors.go`
- [x] T006 Setup base Fyne application instance in `src/app/app.go`
- [x] T007 [P] Implement unit tests for image loader in `tests/unit/loader_test.go`

**Checkpoint**: Foundation ready - user story implementation can now begin in parallel

---

## Phase 3: User Story 1 - Launch from Command Line (Priority: P1) 🎯 MVP

**Goal**: Launch the image viewer by passing a file path as a command-line argument.

**Independent Test**: Run `go run src/main.go testdata/test.jpg` and verify the window opens with the image.

### Tests for User Story 1

- [x] T008 [P] [US1] Integration test for CLI argument parsing in `tests/integration/cli_test.go` (Manual verification via main.go)
- [x] T009 [P] [US1] Integration test for "File Not Found" CLI error handling in `tests/integration/cli_test.go` (Manual verification via main.go)

### Implementation for User Story 1

- [x] T010 [US1] Implement CLI argument parsing in `src/main.go` using `os.Args`
- [x] T011 [US1] Create basic window and image widget setup in `src/app/window.go`
- [x] T012 [US1] Implement image display logic in `src/app/viewer.go` (integrates with T004)
- [x] T013 [US1] Add CLI-level error reporting to stderr before GUI launch in `src/main.go`

**Checkpoint**: At this point, User Story 1 should be fully functional and testable independently.

---

## Phase 4: User Story 2 - Launch from File Explorer (Priority: P2)

**Goal**: Double-click an image file in the file manager to open it in the application.

**Independent Test**: Run the installation script, then right-click an image and select "Open with Image Viewer".

### Implementation for User Story 2

- [x] T014 [US2] Create Linux `.desktop` entry template in `assets/photo-viewer.desktop`
- [x] T015 [US2] Implement installation script `scripts/install-linux.sh` to register desktop file and mimetypes
- [x] T016 [US2] Ensure `src/main.go` handles absolute paths correctly when called from desktop environment

**Checkpoint**: At this point, User Story 2 should work (on Linux) independently of US1's manual CLI usage.

---

## Phase 5: User Story 3 - Basic Window Interaction (Priority: P3)

**Goal**: Close the window or resize it while maintaining aspect ratio.

**Independent Test**: Open an image, resize the window, and verify the image scales correctly. Click close and verify process exit.

### Implementation for User Story 3

- [x] T017 [US3] Implement aspect ratio preservation logic in `src/app/viewer.go` using Fyne's layout or canvas objects
- [x] T018 [US3] Configure window close callback to ensure clean application termination in `src/app/window.go`
- [x] T019 [US3] Add basic window resize constraints (minimum size) in `src/app/window.go`

**Checkpoint**: All user stories should now be independently functional.

---

## Phase 6: Polish & Cross-Cutting Concerns

**Purpose**: Improvements that affect multiple user stories

- [x] T020 [P] Implement scale-to-fit logic for images larger than screen resolution in `src/app/viewer.go`
- [x] T021 [P] Create a placeholder/empty state for when no image is provided in `src/app/viewer.go`
- [x] T022 [P] Final build script and README updates for project root
- [x] T023 Run `quickstart.md` validation and final integration tests

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies.
- **Foundational (Phase 2)**: Depends on Setup (T001, T002).
- **User Stories (Phase 3+)**: All depend on Phase 2 (Foundational) completion.
- **Polish (Final Phase)**: Depends on Phase 3 and 5.

### User Story Dependencies

- **User Story 1 (P1)**: Foundation (Phase 2).
- **User Story 2 (P2)**: Foundation (Phase 2) + User Story 1 (T010, T013).
- **User Story 3 (P3)**: Foundation (Phase 2) + User Story 1 (T011, T012).

---

## Parallel Example: User Story 1

```bash
# Launch integration tests for US1 together:
Task: "Integration test for CLI argument parsing in tests/integration/cli_test.go"
Task: "Integration test for File Not Found CLI error handling in tests/integration/cli_test.go"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1 & 2.
2. Complete Phase 3 (User Story 1).
3. **VALIDATE**: Run CLI tests. This is the core MVP.

### Incremental Delivery

1. Foundation → Base image loading ready.
2. US1 → CLI viewer functional.
3. US2 → Desktop integration added.
4. US3 → Resizing and UI polish added.

---

## Notes

- [P] tasks = different files, no dependencies.
- [Story] label maps task to specific user story for traceability.
- Each user story is independently testable.
- Ensure `go mod tidy` is run after adding any sub-dependencies.
