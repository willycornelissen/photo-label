package main

import (
	"os"
	"path/filepath"

	"photo-viewer/src/app"
	"photo-viewer/src/errors"
)

func main() {
	args := os.Args[1:]

	if len(args) == 0 {
		// Launch empty window or placeholder
		app.RunViewer("")
		return
	}

	imagePath := args[0]
	absPath, err := filepath.Abs(imagePath)
	if err != nil {
		errors.FatalError(err, errors.ExitFileNotFound)
	}

	// Check if file exists
	if _, err := os.Stat(absPath); os.IsNotExist(err) {
		errors.FatalError(err, errors.ExitFileNotFound)
	}

	app.RunViewer(absPath)
}
