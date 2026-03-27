# CLI Contract: Image Viewer

## Synopsis
`viewer [FILE_PATH]`

## Arguments
| Argument | Required | Description |
|----------|----------|-------------|
| FILE_PATH | No | Path to an image file. If omitted, the application opens an empty window or displays a placeholder. |

## Exit Codes
| Code | Meaning |
|------|---------|
| 0 | Normal exit. |
| 1 | File not found or invalid format. |
| 2 | Initialization error (GUI/Dependencies). |
