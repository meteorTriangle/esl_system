package service

import (
	"time"

	"github.com/google/uuid"

	"esl_backend/internal/models"
	"esl_backend/internal/models/dto"
	"esl_backend/internal/repository"
)

type DiscountService struct {
	repo repository.DiscountPatternRepository
}

func NewDiscountService(repo repository.DiscountPatternRepository) *DiscountService {
	return &DiscountService{repo: repo}
}

func (s *DiscountService) List(q repository.PageQuery) (repository.PageResult[models.DiscountPattern], error) {
	return s.repo.List(q)
}

func (s *DiscountService) GetByID(id string) (*models.DiscountPattern, error) {
	return s.repo.GetByID(id)
}

func (s *DiscountService) Create(req *dto.CreateDiscountRequest) (*models.DiscountPattern, error) {
	p := &models.DiscountPattern{
		ID:                uuid.New().String(),
		Name:              req.Name,
		Description:       req.Description,
		PatternArgs:       req.PatternArgs,
		DiscountTimeframe: req.DiscountTimeframe,
		CreatedAt:         time.Now(),
	}
	return p, s.repo.Create(p)
}

func (s *DiscountService) Update(id string, req *dto.UpdateDiscountRequest) (*models.DiscountPattern, error) {
	p, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if req.Name != nil {
		p.Name = *req.Name
	}
	if req.Description != nil {
		p.Description = *req.Description
	}
	if req.PatternArgs != nil {
		p.PatternArgs = *req.PatternArgs
	}
	if req.DiscountTimeframe != nil {
		p.DiscountTimeframe = *req.DiscountTimeframe
	}
	return p, s.repo.Update(p)
}

func (s *DiscountService) Delete(id string) error { return s.repo.Delete(id) }
