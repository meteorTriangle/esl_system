package file

import (
	"os"
	"path/filepath"

	"esl_backend/internal/repository"
)

type fontFileRepo struct{ dir string }

func NewFontFileRepo(dir string) repository.FontFileRepository { return &fontFileRepo{dir: dir} }

func (r *fontFileRepo) List() ([]string, error) {
	entries, err := os.ReadDir(r.dir)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() {
			names = append(names, e.Name())
		}
	}
	return names, nil
}

func (r *fontFileRepo) GetPath(name string) (string, error) {
	p := filepath.Join(r.dir, name)
	if _, err := os.Stat(p); err != nil {
		return "", err
	}
	return p, nil
}

func (r *fontFileRepo) GetBytes(name string) ([]byte, error) {
	return os.ReadFile(filepath.Join(r.dir, name))
}

func (r *fontFileRepo) Save(name string, data []byte) error {
	return os.WriteFile(filepath.Join(r.dir, name), data, 0644)
}

func (r *fontFileRepo) Delete(name string) error {
	return os.Remove(filepath.Join(r.dir, name))
}
