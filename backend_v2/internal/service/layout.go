package service

import (
	"esl_backend/internal/models"
	"esl_backend/internal/repository"
)

// LayoutService 管理 Layout JSON 檔案的 CRUD 操作
type LayoutService struct {
	repo repository.LayoutFileRepository
}

func NewLayoutService(repo repository.LayoutFileRepository) *LayoutService {
	return &LayoutService{repo: repo}
}

func (s *LayoutService) GetAll() ([]models.Layout, error)          { return s.repo.GetAll() }
func (s *LayoutService) GetByID(id string) (*models.Layout, error) { return s.repo.GetByID(id) }
func (s *LayoutService) Create(l *models.Layout) error             { return s.repo.Save(l) }
func (s *LayoutService) Delete(id string) error                    { return s.repo.Delete(id) }

func (s *LayoutService) Update(id string, l *models.Layout) error {
	l.ID = id
	return s.repo.Save(l)
}
