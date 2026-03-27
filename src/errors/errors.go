package errors

import (
	"fmt"
	"os"
)

// ExitCode represents the application exit status
type ExitCode int

const (
	ExitSuccess   ExitCode = 0
	ExitFileNotFound ExitCode = 1
	ExitGUIError  ExitCode = 2
)

// ReportError prints a user-friendly error message to stderr.
func ReportError(err error) {
	fmt.Fprintf(os.Stderr, "Error: %v\n", err)
}

// FatalError prints an error message and exits with the given code.
func FatalError(err error, code ExitCode) {
	ReportError(err)
	os.Exit(int(code))
}
