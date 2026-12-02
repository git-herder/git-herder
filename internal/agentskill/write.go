package agentskill

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// ErrExists — хотя бы один файл набора уже лежит на диске, а замены нет.
var ErrExists = errors.New("skill file already exists")

// Write записывает все файлы набора.
// Без force существующий файл останавливает запись до первого изменения.
// С force каждый файл набора заменяется целиком.
func Write(paths []string, versionLine string, force bool) error {
	if len(paths) == 0 {
		return fmt.Errorf("empty skill file set")
	}
	bodies := make([]string, len(paths))
	for i, path := range paths {
		body, err := Content(path, versionLine)
		if err != nil {
			return err
		}
		bodies[i] = body
	}
	if !force {
		for _, path := range paths {
			if _, err := os.Lstat(path); err == nil {
				return fmt.Errorf("%w: %s", ErrExists, path)
			} else if !os.IsNotExist(err) {
				return err
			}
		}
	}
	for i, path := range paths {
		if err := writeAtomic(path, []byte(bodies[i])); err != nil {
			return err
		}
	}
	return nil
}

// writeAtomic пишет файл через временный в том же каталоге и затем заменяет цель.
// Обрыв не оставляет обрезанный файл на конечном пути.
func writeAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".githerd-skill-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	done := false
	defer func() {
		if !done {
			_ = os.Remove(tmpName)
		}
	}()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Chmod(0o644); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		// На Windows Rename не заменяет существующий файл.
		if rmErr := os.Remove(path); rmErr != nil {
			return err
		}
		if err := os.Rename(tmpName, path); err != nil {
			return err
		}
	}
	done = true
	return nil
}
