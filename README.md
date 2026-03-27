# Go Photo Viewer

A simple image viewer built with Go and the Fyne GUI library.

## Features
- Load images from command line.
- Support for JPEG, PNG, GIF, BMP, and WebP.
- Linux desktop integration (double-click images to open).
- Maintains aspect ratio on resize.

## Prerequisites
- Go 1.22+
- C compiler (for Fyne)
- OpenGL development headers

## Build
```bash
go build -o viewer src/main.go
```

## Install (Linux)
```bash
./scripts/install-linux.sh ./viewer
```
