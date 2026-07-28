package repository

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
)

type LocalStorage struct {
	root string
}

func NewLocalStorage(root string) *LocalStorage {
	return &LocalStorage{root: root}
}

func (s *LocalStorage) Save(
	ctx context.Context,
	directory string,
	fileName string,
	data []byte,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	targetDirectory := filepath.Join(s.root, directory)
	if err := os.MkdirAll(targetDirectory, 0o750); err != nil {
		return fmt.Errorf("create upload directory: %w", err)
	}

	target := filepath.Join(targetDirectory, fileName)
	if err := os.WriteFile(target, data, 0o640); err != nil {
		return fmt.Errorf("write uploaded image: %w", err)
	}
	return nil
}
