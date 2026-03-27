# Research: Image Viewer in Go

## GUI Library for Go

### Decision
`fyne.io/fyne/v2`

### Rationale
- Cross-platform support (Linux, Windows, macOS).
- Easy to use for simple image display and windowing.
- Good performance for basic image viewing.
- Supports resizing and aspect ratio management out of the box.
- Minimal CGO dependencies compared to GTK or Qt wrappers.

### Alternatives considered
- `github.com/hajimehoshi/ebiten/v2`: More suited for games; might be overkill and requires more boilerplate for window management.
- `gotk3/gotk3`: Requires GTK3 installed on the system; can be complex to build and distribute.
- `gioui.org`: Very powerful but has a steeper learning curve (immediate mode GUI).

---

## Image Loading in Go

### Decision
Use standard library `image` package with side-effect imports for formats.

### Rationale
- `image/jpeg` and `image/png` are in the standard library.
- `golang.org/x/image/webp` and `golang.org/x/image/bmp` provide support for the other requested formats.
- Registering them via `import _ "image/jpeg"` etc. allows `image.Decode` to work seamlessly.

### Alternatives considered
- Third-party imaging libraries (e.g., `disintegration/imaging`): Good for processing, but standard library is sufficient for just loading and displaying.

---

## CLI Argument Handling

### Decision
`os.Args` for simplicity.

### Rationale
- The requirement is just a single optional file path.
- `os.Args` is sufficient without adding heavy dependencies like `cobra`.

### Alternatives considered
- `flag` package: Good if we needed flags (e.g., `-v`), but not strictly necessary for a single positional argument.

---

## OS Integration (Linux)

### Decision
Generate a `.desktop` file.

### Rationale
- Standard way on Linux to associate file types with applications.
- Can be placed in `~/.local/share/applications/` or `/usr/share/applications/`.
- `MimeType` field in the `.desktop` file handles the association.

### Alternatives considered
- Manual `xdg-mime` commands: More complex and less portable than a desktop file.
