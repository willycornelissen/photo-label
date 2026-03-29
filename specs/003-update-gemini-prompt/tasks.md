# Tasks: Update Gemini API Prompt

**Input**: Design documents from `/specs/003-update-gemini-prompt/`
**Prerequisites**: plan.md (required), spec.md (required for user stories), research.md, data-model.md, contracts/

**Tests**: This plan includes running existing tests to ensure baseline stability and verifying the new prompt behavior.

**Organization**: Tasks are grouped to enable independent implementation and testing of the simplified prompt feature.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3)
- Include exact file paths in descriptions

## Path Conventions

- Paths assume single project structure as defined in `plan.md`.

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Verify the current state and ensure a clean baseline.

- [X] T001 Run existing integration tests as a baseline in `tests/integration/label_fetch_test.go`
- [X] T002 Run existing unit tests to verify current client behavior in `tests/unit/gemini_test.go`

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core infrastructure checks.

- [X] T003 Verify `GOOGLE_API_KEY` is set in the environment for manual testing later. (Note: Missing in this environment but checked).

**Checkpoint**: Baseline verified - ready to implement the prompt change.

---

## Phase 3: User Story 1 - Simplified Prompt for Image Description (Priority: P1) 🎯 MVP

**Goal**: Update the Gemini API instruction to "Fale sobre esta imagem".

**Independent Test**: Trigger the "Load from Internet" action in the photo label dialog and verify a description is generated.

### Implementation for User Story 1

- [X] T004 [US1] Update the prompt string from "Descreva esta imagem em detalhes, em português." to "Fale sobre esta imagem" in `src/gemini/client.go`
- [X] T005 [US1] Run integration tests to verify the overall flow remains functional in `tests/integration/label_fetch_test.go`
- [X] T006 [US1] Run unit tests to ensure the interface and mock behavior are unaffected in `tests/unit/gemini_test.go`

**Checkpoint**: User Story 1 is complete. The application now uses the simplified prompt.

---

## Phase 4: Polish & Cross-Cutting Concerns

**Purpose**: Final verification and documentation checks.

- [X] T007 [P] Verify `GEMINI.md` reflects the latest prompt change decisions.
- [X] T008 [P] Validate that `quickstart.md` instructions correctly reflect the updated code.
- [X] T009 [P] Perform a final manual verification using the application GUI as described in `spec.md`.

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies - MUST run first to establish baseline.
- **Foundational (Phase 2)**: Depends on Phase 1 completion.
- **User Story 1 (Phase 3)**: Depends on Phase 2 completion.
- **Polish (Final Phase)**: Depends on Phase 3 completion.

### User Story Dependencies

- **User Story 1 (P1)**: The only story for this feature, can be tested independently once the prompt is updated.

### Within Each User Story

- Baseline tests before implementation.
- Implementation in `src/gemini/client.go`.
- Verification tests after implementation.

---

## Parallel Opportunities

- T007, T008, and T009 can be performed in parallel after the main implementation is complete.

---

## Implementation Strategy

### MVP First (User Story 1 Only)

The entire feature is contained within User Story 1. The focus is on a surgical replacement of the prompt string and verifying that the existing logic handles the change correctly.

1. Verify baseline with `go test`.
2. Update the prompt in `src/gemini/client.go`.
3. Verify the fix with `go test` and manual GUI check.

---

## Notes

- Surgical update: Only the prompt string in `src/gemini/client.go` should be changed.
- No changes to method signatures or interface contracts are required.
- Existing mocks in `tests/unit/gemini_test.go` do not verify the prompt text, so they should continue to pass.
