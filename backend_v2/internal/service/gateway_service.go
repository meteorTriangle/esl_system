package service

import (
	"time"

	"github.com/google/uuid"

	"esl_backend/internal/models"
	"esl_backend/internal/models/dto"
	"esl_backend/internal/repository"
)

type GatewayService struct {
	repo repository.GatewayRepository
}

func NewGatewayService(repo repository.GatewayRepository) *GatewayService {
	return &GatewayService{repo: repo}
}

func (s *GatewayService) GetAll() ([]models.Gateway, error) {
	return s.repo.GetAll()
}

func (s *GatewayService) GetByID(id string) (*models.Gateway, error) {
	return s.repo.GetByID(id)
}

func (s *GatewayService) Create(req *dto.CreateGatewayRequest) (*models.Gateway, error) {
	gw := &models.Gateway{
		ID:        uuid.New().String(),
		Name:      req.Name,
		IPAddress: req.IPAddress,
		Status:    "offline",
		CreatedAt: time.Now(),
	}
	return gw, s.repo.Create(gw)
}

func (s *GatewayService) Update(id string, req *dto.UpdateGatewayRequest) (*models.Gateway, error) {
	gw, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	gw.Name = req.Name
	if req.IPAddress != "" {
		gw.IPAddress = req.IPAddress
	}
	return gw, s.repo.Update(gw)
}

func (s *GatewayService) Delete(id string) error {
	return s.repo.Delete(id)
}

func (s *GatewayService) UpdateStatus(id string, status string, lastSeenAt *time.Time) error {
	return s.repo.UpdateStatus(id, status, lastSeenAt)
}
