#!/bin/bash

# Get the absolute path of the executable
EXEC_PATH=$(realpath "$1")

if [ -z "$1" ] || [ ! -f "$EXEC_PATH" ]; then
    echo "Usage: $0 /path/to/viewer/executable"
    exit 1
fi

DESKTOP_FILE="$HOME/.local/share/applications/photo-viewer.desktop"
TEMPLATE="assets/photo-viewer.desktop"

mkdir -p "$(dirname "$DESKTOP_FILE")"

# Replace the executable path in the desktop file
sed "s|PHOTO_VIEWER_EXEC|$EXEC_PATH|g" "$TEMPLATE" > "$DESKTOP_FILE"

# Update desktop database
update-desktop-database "$(dirname "$DESKTOP_FILE")"

echo "Installation complete! The application is now associated with common image formats."
