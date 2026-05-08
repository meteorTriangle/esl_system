package service

import (
	"esl-backend/internal/models"
	"esl-backend/internal/repository/mysql"

	"github.com/google/uuid"
)

type TemplateService struct {
	repo *mysql.TemplateRepository
}

func NewTemplateService(repo *mysql.TemplateRepository) *TemplateService {
	return &TemplateService{repo: repo}
}

type CreateTemplateReq struct {
	Name         string `json:"name" binding:"required"`
	Width        int    `json:"width" binding:"required"`
	Height       int    `json:"height" binding:"required"`
	ColorMode    string `json:"color_mode" binding:"required"` // BW, BWR, BYWR
	PanelModel   string `json:"panel_model"`
	FontFamily   string `json:"font_family"`
	LayoutConfig string `json:"layout_config"` // JSON 格式的元素配置
}

type UpdateTemplateReq struct {
	Name         string `json:"name"`
	Width        int    `json:"width"`
	Height       int    `json:"height"`
	ColorMode    string `json:"color_mode"`
	PanelModel   string `json:"panel_model"`
	FontFamily   string `json:"font_family"`
	LayoutConfig string `json:"layout_config"`
}

func (s *TemplateService) CreateTemplate(req CreateTemplateReq) (*models.Template, error) {
	template := &models.Template{
		ID:           uuid.New().String(),
		Name:         req.Name,
		Width:        req.Width,
		Height:       req.Height,
		ColorMode:    req.ColorMode,
		PanelModel:   req.PanelModel,
		FontFamily:   req.FontFamily,
		LayoutConfig: req.LayoutConfig,
	}

	if template.FontFamily == "" {
		template.FontFamily = "NotoSansSC-Regular.ttf"
	}
	if template.LayoutConfig == "" {
		template.LayoutConfig = "[]"
	}

	err := s.repo.Create(template)
	if err != nil {
		return nil, err
	}
	return template, nil
}

func (s *TemplateService) GetAllTemplates() ([]models.Template, error) {
	return s.repo.GetAll()
}

func (s *TemplateService) GetTemplateByID(id string) (*models.Template, error) {
	return s.repo.GetByID(id)
}

func (s *TemplateService) UpdateTemplate(id string, req UpdateTemplateReq) (*models.Template, error) {
	template, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if req.Name != "" {
		template.Name = req.Name
	}
	if req.Width > 0 {
		template.Width = req.Width
	}
	if req.Height > 0 {
		template.Height = req.Height
	}
	if req.ColorMode != "" {
		template.ColorMode = req.ColorMode
	}
	if req.PanelModel != "" {
		template.PanelModel = req.PanelModel
	}
	if req.FontFamily != "" {
		template.FontFamily = req.FontFamily
	}
	if req.LayoutConfig != "" {
		template.LayoutConfig = req.LayoutConfig
	}

	err = s.repo.Update(template)
	if err != nil {
		return nil, err
	}
	return template, nil
}

func (s *TemplateService) DeleteTemplate(id string) error {
	return s.repo.Delete(id)
}
