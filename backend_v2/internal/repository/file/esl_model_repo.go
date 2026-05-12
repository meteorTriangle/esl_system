package file

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"esl_backend/internal/models"
	"esl_backend/internal/repository"
)

type eslModelFileRepo struct{ dir string }

func NewESLModelFileRepo(dir string) repository.ESLModelFileRepository {
	return &eslModelFileRepo{dir: dir}
}

func (r *eslModelFileRepo) GetAll() ([]models.ESLModel, error) {
	entries, err := os.ReadDir(r.dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var list []models.ESLModel
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".model.json") {
			data, err := os.ReadFile(filepath.Join(r.dir, e.Name()))
			if err != nil {
				continue
			}
			var m models.ESLModel
			if err := json.Unmarshal(data, &m); err != nil {
				continue
			}
			list = append(list, m)
		}
	}
	return list, nil
}

func (r *eslModelFileRepo) GetByID(id string) (*models.ESLModel, error) {
	data, err := os.ReadFile(filepath.Join(r.dir, id+".model.json"))
	if err != nil {
		return nil, err
	}
	var m models.ESLModel
	return &m, json.Unmarshal(data, &m)
}

func (r *eslModelFileRepo) Save(m *models.ESLModel) error {
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(r.dir, m.ID+".model.json"), data, 0644)
}

func (r *eslModelFileRepo) Delete(id string) error {
	return os.Remove(filepath.Join(r.dir, id+".model.json"))
}
