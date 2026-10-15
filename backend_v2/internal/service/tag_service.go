package service

import (
	"esl_backend/internal/models"
	"esl_backend/internal/models/dto"
	"esl_backend/internal/repository"
)

type TagService struct {
	tagRepo   repository.TagRepository
	wsManager *WSManager
}

func NewTagService(tagRepo repository.TagRepository, wsManager *WSManager) *TagService {
	return &TagService{tagRepo: tagRepo, wsManager: wsManager}
}

func (s *TagService) List(q repository.PageQuery) (repository.PageResult[models.Tag], error) {
	return s.tagRepo.List(q)
}

func (s *TagService) GetByMAC(mac string) (*models.Tag, error) {
	return s.tagRepo.GetByMAC(mac)
}

// Create upserts a tag: if a tag with the same MAC already exists it is
// overwritten (all fields replaced), otherwise a new record is created.
func (s *TagService) Create(req *dto.CreateTagRequest) (*models.Tag, error) {
        tag := &models.Tag{
                MacAddress: req.MacAddress,
                GatewayID:  req.GatewayID,
                TemplateID: req.TemplateID,
                EslModel:   req.ESLModel,
                SyncStatus: "pending",
        }
        if req.ProductID != "" {
                tag.ProductID = &req.ProductID
        }

	// If the MAC already exists, overwrite it instead of returning an error.
	if _, err := s.tagRepo.GetByMAC(req.MacAddress); err == nil {
		return tag, s.tagRepo.Update(tag)
	}
	return tag, s.tagRepo.Create(tag)
}

func (s *TagService) Update(mac string, req *dto.UpdateTagRequest) (*models.Tag, error) {
	tag, err := s.tagRepo.GetByMAC(mac)
	if err != nil {
		return nil, err
	}
	if req.GatewayID != nil {
		tag.GatewayID = *req.GatewayID
	}
	if req.ProductID != nil {
		tag.ProductID = req.ProductID
	}
	if req.TemplateID != nil {
		tag.TemplateID = *req.TemplateID
	}
	if req.ESLModel != nil {
		tag.EslModel = *req.ESLModel
	}
	return tag, s.tagRepo.Update(tag)
}

func (s *TagService) Delete(mac string) error { return s.tagRepo.Delete(mac) }

// Refresh 觸發標籤畫面刷新（Phase 9 渲染引擎完成後填入完整邏輯）
func (s *TagService) Refresh(mac string) error {
	tag, err := s.tagRepo.GetByMAC(mac)
	if err != nil {
		return err
	}
	tag.SyncStatus = "pending"
	return s.tagRepo.Update(tag)
}
