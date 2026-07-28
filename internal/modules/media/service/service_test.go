package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"dalibra-api/internal/modules/media/domain"
)

type storageSpy struct {
	directory string
}

func (s *storageSpy) Save(
	_ context.Context,
	directory string,
	_ string,
	_ []byte,
) error {
	s.directory = directory
	return nil
}

func TestUploadClothingImage(t *testing.T) {
	storage := &storageSpy{}
	imageService := New(storage, 1024)
	jpeg := append(
		[]byte{0xff, 0xd8, 0xff, 0xe0, 0x00, 0x10, 'J', 'F', 'I', 'F', 0x00},
		make([]byte, 32)...,
	)

	image, err := imageService.UploadClothingImage(
		context.Background(),
		strings.NewReader(string(jpeg)),
	)
	if err != nil {
		t.Fatalf("UploadClothingImage() error = %v", err)
	}
	if image.ContentType != "image/jpeg" {
		t.Fatalf("ContentType = %q, want image/jpeg", image.ContentType)
	}
	if storage.directory != clothingDirectory {
		t.Fatalf("directory = %q, want %q", storage.directory, clothingDirectory)
	}
	if !strings.HasSuffix(image.URL, ".jpg") {
		t.Fatalf("URL = %q, want .jpg suffix", image.URL)
	}
}

func TestUploadClothingImageRejectsUnsupportedType(t *testing.T) {
	imageService := New(&storageSpy{}, 1024)

	_, err := imageService.UploadClothingImage(
		context.Background(),
		strings.NewReader("plain text"),
	)
	if !errors.Is(err, domain.ErrInvalidImage) {
		t.Fatalf("error = %v, want ErrInvalidImage", err)
	}
}

func TestUploadClothingImageRejectsOversizeFile(t *testing.T) {
	imageService := New(&storageSpy{}, 4)

	_, err := imageService.UploadClothingImage(
		context.Background(),
		strings.NewReader("12345"),
	)
	if !errors.Is(err, domain.ErrImageTooLarge) {
		t.Fatalf("error = %v, want ErrImageTooLarge", err)
	}
}
