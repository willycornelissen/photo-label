# Data Model: Image Viewer

## Entities

### Image
Represents an image loaded from disk for display.

| Field | Type | Description |
|-------|------|-------------|
| Path | string | Absolute path to the image file. |
| Format | string | The detected format (jpeg, png, webp, etc.). |
| Width | int | Original image width in pixels. |
| Height | int | Original image height in pixels. |
| Raw | image.Image | The decoded image data in memory. |

### Application State
Maintains the current state of the GUI.

| Field | Type | Description |
|-------|------|-------------|
| CurrentFile | string | Path of the currently viewed file. |
| WindowSize | fyne.Size | Current dimensions of the window. |
| ZoomFactor | float64 | Scaling factor (if zoom implemented). |
