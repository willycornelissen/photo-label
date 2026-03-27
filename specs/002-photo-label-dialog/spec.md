# Feature Specification: Photo Label Button & Dialog

**Feature Branch**: `002-photo-label-dialog`  
**Created**: 2026-03-27  
**Status**: Draft  
**Input**: User description: "Adicione um botão em forma de uma imagem transparente no canto inferior da imagem e que ao ser clicado abra um díalogo que mostrará, caso exista, o arquivo com o nome da imagem e a extensão .label. Se o arquivo não existir será mostrado um diálogo com um botão para carregar a descrição de uma API da internet."

## User Scenarios & Testing *(mandatory)*

### User Story 1 - View Existing Photo Labels (Priority: P1)

As a user viewing a photo, I want to easily see its label information if it exists, so that I can understand the context of the image.

**Why this priority**: Core functionality of the feature. Accessing local metadata is the primary use case.

**Independent Test**: Can be tested by opening an image that has a corresponding `.label` file in the same directory. Clicking the overlay button should display the file content.

**Acceptance Scenarios**:

1. **Given** a photo named `vacation.jpg` and a file named `vacation.label` exists, **When** I click the transparent button in the bottom corner of the photo, **Then** a dialog opens showing the text content of `vacation.label`.
2. **Given** the label dialog is open, **When** I read the content, **Then** I can close the dialog and return to the photo view.

---

### User Story 2 - Fetch Label from API (Priority: P2)

As a user viewing a photo without a local label, I want the option to fetch a description from an online service so that I can still get information about the image.

**Why this priority**: Provides a fallback when local data is missing, enhancing the user experience.

**Independent Test**: Can be tested by opening an image that does NOT have a `.label` file. Clicking the button should show a "Load from API" option.

**Acceptance Scenarios**:

1. **Given** a photo named `mystery.jpg` and no `mystery.label` exists, **When** I click the transparent button, **Then** a dialog opens stating the label is missing and providing a "Load from Internet" button.
2. **Given** the "missing label" dialog is open, **When** I click "Load from Internet", **Then** the system attempts to fetch the description from the configured API.

---

### Edge Cases

- **File Permission Errors**: How does the system handle cases where the `.label` file exists but cannot be read?
- **API Unavailability**: What happens if the user clicks "Load from Internet" but the API is down or there is no internet connection?
- **Empty Label File**: How is an existing but empty `.label` file displayed?

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: System MUST display a transparent image button as an overlay in the bottom corner of the currently viewed photo.
- **FR-002**: System MUST identify the potential label file by changing the photo's file extension to `.label` (e.g., `img.png` -> `img.label`).
- **FR-003**: System MUST check for the existence of the label file when the button is clicked.
- **FR-004**: If the file exists, the system MUST open a dialog displaying the file's text content.
- **FR-005**: If the file does NOT exist, the system MUST open a dialog with a button to trigger an API fetch for the label.
- **FR-006**: The transparent button MUST be accessible regardless of the photo's aspect ratio or zoom level.

### Key Entities *(include if feature involves data)*

- **Photo Label**: Represents the metadata associated with an image, stored either locally as a `.label` file or retrieved from a remote service.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Users can access the label dialog with a single click from the main photo view.
- **SC-002**: Label content (if local) is displayed within 250ms of the button click.
- **SC-003**: 100% of valid `.label` files in the same directory as the image are correctly identified.
- **SC-004**: Users receive a clear error message if the API fetch fails or the file is unreadable.

## Assumptions

- **Button Location**: The "bottom corner" is assumed to be the bottom-right corner for standard LTR interfaces.
- **Label Format**: `.label` files are assumed to be UTF-8 encoded plain text files.
- **API Configuration**: The API endpoint and credentials (if any) are already configured or will be handled by the system's settings.
- **Visual Style**: The "transparent image" button will have enough contrast to be visible on both very light and very dark photos.
