# Quickstart: Image Viewer in Go

## Prerequisites
- Go 1.22+
- C compiler (GCC/Clang) for Fyne dependencies.
- Graphics development headers (e.g., `libgl1-mesa-dev`, `libx11-dev` on Linux).

## Build
```bash
go mod tidy
go build -o viewer src/main.go
```

## Run from CLI
```bash
./viewer /path/to/my/image.jpg
```

## Install on Linux (Desktop integration)
```bash
./scripts/install-linux.sh
```
This will associate the viewer with common image formats in your file manager.
