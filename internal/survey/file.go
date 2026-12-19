package survey

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

func Load(path string) (*Survey, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	s, err := Parse(string(data))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if err := s.Validate(); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return s, nil
}

const newFilePerm = fs.FileMode(0o644)

func LoadOrCreate(path string) (*Survey, error) {
	s, err := Load(path)
	if !errors.Is(err, fs.ErrNotExist) {
		return s, err
	}
	s = New(DefaultMaxOptions)
	if err := Save(path, s); err != nil {
		return nil, fmt.Errorf("create %s: %w", path, err)
	}
	return s, nil
}

func Save(path string, s *Survey) error {
	perm := newFilePerm
	if info, err := os.Stat(path); err == nil {
		perm = info.Mode().Perm()
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}

	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())

	err = writeTemp(tmp, s.Format(), perm)
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

func writeTemp(f *os.File, data string, perm fs.FileMode) error {
	if _, err := f.WriteString(data); err != nil {
		return err
	}
	if err := f.Chmod(perm); err != nil {
		return err
	}
	return f.Sync()
}
