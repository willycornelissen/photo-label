package loader

import (
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
	"strings"

	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/webp"
)

// LabelStore defines the operations for photo labels.
type LabelStore interface {
	CheckLabel(photoPath string) (bool, error)
	LoadLabel(photoPath string) (string, error)
	SaveLabel(photoPath string, content string) error
}

// FileLabelStore implements LabelStore for local files.
type FileLabelStore struct{}

// NewFileLabelStore creates a new FileLabelStore.
func NewFileLabelStore() *FileLabelStore {
	return &FileLabelStore{}
}

func (s *FileLabelStore) getLabelPath(photoPath string) string {
	ext := filepath.Ext(photoPath)
	return strings.TrimSuffix(photoPath, ext) + ".label"
}

// CheckLabel checks if a label file exists for the given photo path.
func (s *FileLabelStore) CheckLabel(photoPath string) (bool, error) {
	labelPath := s.getLabelPath(photoPath)
	_, err := os.Stat(labelPath)
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, err
}

// LoadLabel loads the label content from the file.
func (s *FileLabelStore) LoadLabel(photoPath string) (string, error) {
	labelPath := s.getLabelPath(photoPath)
	data, err := os.ReadFile(labelPath)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// SaveLabel saves the label content to a file.
func (s *FileLabelStore) SaveLabel(photoPath string, content string) error {
	labelPath := s.getLabelPath(photoPath)
	return os.WriteFile(labelPath, []byte(content), 0644)
}

// LoadImage reads and decodes an image file from the given path.
func LoadImage(path string) (image.Image, string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, "", err
	}
	defer file.Close()

	img, format, err := image.Decode(file)
	if err != nil {
		return nil, "", err
	}

	return img, format, nil
}
