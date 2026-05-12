package file

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"esl_backend/internal/models"
	"esl_backend/internal/repository"
)

type layoutFileRepo struct{ dir string }

func NewLayoutFileRepo(dir string) repository.LayoutFileRepository {
	return &layoutFileRepo{dir: dir}
}

func (r *layoutFileRepo) GetAll() ([]models.Layout, error) {
	entries, err := os.ReadDir(r.dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var list []models.Layout
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".layout.json") {
			data, err := os.ReadFile(filepath.Join(r.dir, e.Name()))
			if err != nil {
				continue
			}
			var l models.Layout
			if err := json.Unmarshal(data, &l); err != nil {
				continue
			}
			list = append(list, l)
		}
	}
	return list, nil
}

func (r *layoutFileRepo) GetByID(id string) (*models.Layout, error) {
	data, err := os.ReadFile(filepath.Join(r.dir, id+".layout.json"))
	if err != nil {
		return nil, fmt.Errorf("layout %s not found", id)
	}
	var l models.Layout
	return &l, json.Unmarshal(data, &l)
}

func (r *layoutFileRepo) Save(l *models.Layout) error {
	data, err := json.MarshalIndent(l, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(r.dir, l.ID+".layout.json"), data, 0644)
}

func (r *layoutFileRepo) Delete(id string) error {
	return os.Remove(filepath.Join(r.dir, id+".layout.json"))
}
