package service

import (
	"esl_backend/internal/models"
	"esl_backend/internal/repository"
)

type ESLModelService struct {
	repo repository.ESLModelFileRepository
}

func NewESLModelService(repo repository.ESLModelFileRepository) *ESLModelService {
	return &ESLModelService{repo: repo}
}

func (s *ESLModelService) GetAll() ([]models.ESLModel, error)          { return s.repo.GetAll() }
func (s *ESLModelService) GetByID(id string) (*models.ESLModel, error) { return s.repo.GetByID(id) }
func (s *ESLModelService) Create(m *models.ESLModel) error             { return s.repo.Save(m) }
func (s *ESLModelService) Delete(id string) error                      { return s.repo.Delete(id) }

func (s *ESLModelService) Update(id string, m *models.ESLModel) error {
	m.ID = id
	return s.repo.Save(m)
}
