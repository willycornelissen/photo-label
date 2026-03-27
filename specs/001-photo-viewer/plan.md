# Implementation Plan: Image Viewer Application

**Branch**: `001-photo-viewer` | **Date**: 2026-03-27 | **Spec**: `/specs/001-photo-viewer/spec.md`
**Input**: Feature specification from `/specs/001-photo-viewer/spec.md`

## Summary

Build a GUI image viewer in Go using the `fyne` library. It will support major formats (JPEG, PNG, GIF, BMP, WebP) and handle both CLI arguments and file explorer launches.

## Technical Context

**Language/Version**: Go 1.22+
**Primary Dependencies**: `fyne.io/fyne/v2`, `golang.org/x/image`
**Storage**: N/A
**Testing**: Go `testing` package
**Target Platform**: Linux Desktop (primary), Windows/macOS supportable via Fyne
**Project Type**: Desktop Application / CLI Tool
**Performance Goals**: Window launch and image load in < 1s
**Constraints**: Scale-to-fit with aspect ratio preserved; handle non-existent files gracefully
**Scale/Scope**: Single-purpose utility tool

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

- [x] Standard Go toolchain (go mod)
- [x] Use of `fyne` for GUI (modern, cross-platform)
- [x] Standard `image` package integration

## Project Structure

### Documentation (this feature)

```text
specs/001-photo-viewer/
├── plan.md              # This file
├── research.md          # Research findings
├── data-model.md        # Data entities
├── quickstart.md        # How to run
├── contracts/           # CLI/GUI contracts
└── tasks.md             # Implementation tasks (Phase 2)
```

### Source Code (repository root)

```text
src/
├── app/                 # Main GUI logic
│   ├── window.go        # Window setup and interaction
│   └── viewer.go        # Image viewing component
├── internal/
│   └── loader/          # Image loading logic (format registration)
└── main.go              # Entry point (CLI arg handling)

scripts/
└── install-linux.sh     # Script to generate .desktop file and associate mimetypes

tests/
├── integration/         # CLI launch tests
└── unit/                # Loader and resizing logic tests
```

**Structure Decision**: Single project layout, separated into internal logic and app-level window management.

## Complexity Tracking

> **Fill ONLY if Constitution Check has violations that must be justified**

| Violation | Why Needed | Simpler Alternative Rejected Because |
|-----------|------------|-------------------------------------|
| N/A       |            |                                     |
