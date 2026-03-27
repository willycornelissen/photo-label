# Feature Specification: Image Viewer Application

**Feature Branch**: `001-photo-viewer`  
**Created**: 2026-03-27  
**Status**: Draft  
**Input**: User description: "Uma aplicação que visualize imagens a partir da imagem fornecida como parâmetro na linha de comando e através do duplo clique em um arquivo de imagem."

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Launch from Command Line (Priority: P1)

As a developer or power user, I want to launch the image viewer by passing a file path as a command-line argument so that I can quickly view images without using a mouse.

**Why this priority**: Core requirement specified by the user. It's the primary way to interact with the tool from a terminal.

**Independent Test**: Can be fully tested by running the executable followed by an image path (e.g., `viewer myimage.jpg`) and verifying the image is displayed.

**Acceptance Scenarios**:

1. **Given** a valid image file path, **When** the application is launched with that path as an argument, **Then** a window opens displaying the image.
2. **Given** an invalid or non-existent file path, **When** the application is launched, **Then** an appropriate error message is displayed (either in the terminal or in a window).

---

### User Story 2 - Launch from File Explorer (Priority: P2)

As a general user, I want to double-click an image file in my file manager and have it open in the application so that I can view images intuitively.

**Why this priority**: Key requirement for desktop integration and ease of use.

**Independent Test**: Can be tested by configuring the OS to open a specific image format with this application and double-clicking a file of that format.

**Acceptance Scenarios**:

1. **Given** the application is associated with `.jpg` files in the OS, **When** a user double-clicks a `.jpg` file, **Then** the application launches and displays that image.

---

### User Story 3 - Basic Window Interaction (Priority: P3)

As a user, I want to be able to close the window or resize it to fit my needs so that I have control over my desktop environment.

**Why this priority**: Essential for any GUI application to be usable.

**Independent Test**: Can be tested by clicking the close button or dragging window borders.

**Acceptance Scenarios**:

1. **Given** an open image window, **When** the user clicks the close button, **Then** the application terminates.
2. **Given** an open image window, **When** the user resizes the window, **Then** the image scales appropriately to fit the new dimensions (maintaining aspect ratio).

---

### Edge Cases

- **Large Images**: What happens when an image is larger than the screen resolution? (Expected: scale to fit).
- **Unsupported Formats**: How does the system handle a file that is not an image but has an image extension?
- **Multiple Arguments**: What happens if the user provides multiple file paths in the command line? (Assumption: open the first one).

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: System MUST accept a single file path as a command-line argument.
- **FR-002**: System MUST be capable of being registered as a default handler for image files in the operating system.
- **FR-003**: System MUST display the image in a graphical window.
- **FR-004**: System MUST maintain the image aspect ratio when displaying or resizing.
- **FR-005**: System MUST support major image formats: JPEG, PNG, GIF, BMP, and WebP.
- **FR-006**: System MUST handle "File Not Found" or "Permission Denied" errors gracefully by showing a message to the user.

### Key Entities *(include if feature involves data)*

- **Image File**: Represents the source data on disk. Attributes include path, format, dimensions, and raw pixel data.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: The application window opens and displays the image in under 1 second after execution.
- **SC-002**: 100% of valid image files (of supported formats) provided via CLI are correctly displayed.
- **SC-003**: The application terminates immediately upon closing the main window.

## Assumptions

- **Operating System**: The application is intended for Linux (based on current environment), but cross-platform support might be a future goal.
- **Image Scaling**: The image will be scaled down to fit the initial window size if it exceeds the screen dimensions.
- **Instance Behavior**: Each image opened (via CLI or double-click) will launch in a new, independent window instance.
- **Navigation**: Support for "Next" or "Previous" image in the same folder is out of scope for this initial version unless specified.
