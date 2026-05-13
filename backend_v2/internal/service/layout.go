package service

import (
	"bytes"
	"encoding/json"
	"image/png"

	"esl_backend/internal/models"
	"esl_backend/internal/repository"
	"esl_backend/internal/service/render"
)

// LayoutService 管理 Layout JSON 檔案的 CRUD 操作，並提供渲染功能。
type LayoutService struct {
	repo         repository.LayoutFileRepository
	eslModelRepo repository.ESLModelFileRepository
	engine       *render.Engine
}

func NewLayoutService(
	repo repository.LayoutFileRepository,
	eslModelRepo repository.ESLModelFileRepository,
	fontRepo repository.FontFileRepository,
	layoutsDir string,
) *LayoutService {
	eng := render.NewEngine(fontRepo, layoutsDir)
	return &LayoutService{repo: repo, eslModelRepo: eslModelRepo, engine: eng}
}

func (s *LayoutService) GetAll() ([]models.Layout, error)          { return s.repo.GetAll() }
func (s *LayoutService) GetByID(id string) (*models.Layout, error) { return s.repo.GetByID(id) }

// RenderESL renders a layout to ESL binary format with live product data.
func (s *LayoutService) RenderESL(layoutID string, data map[string]string) ([]byte, string, int, int, error) {
	l, err := s.repo.GetByID(layoutID)
	if err != nil {
		return nil, "", 0, 0, err
	}
	var eslModel *models.ESLModel
	if l.PanelModel != "" && s.eslModelRepo != nil {
		eslModel, _ = s.eslModelRepo.GetByID(l.PanelModel)
	}
	cm := ""
	if eslModel != nil {
		cm = eslModel.ColorMode
	}
	if cm == "" {
		cm = "BW"
	}
	raw, err := s.engine.Render(l, eslModel, data, cm)
	if err != nil {
		return nil, "", 0, 0, err
	}
	return raw, cm, l.Width, l.Height, nil
}
func (s *LayoutService) Create(l *models.Layout) error             { return s.repo.Save(l) }
func (s *LayoutService) Delete(id string) error                    { return s.repo.Delete(id) }

func (s *LayoutService) Update(id string, l *models.Layout) error {
	l.ID = id
	return s.repo.Save(l)
}

// Preview renders the layout using preview_value fields and returns the ESL binary bitmap.
func (s *LayoutService) Preview(id string, colorModeOverride string) ([]byte, string, error) {
	l, err := s.repo.GetByID(id)
	if err != nil {
		return nil, "", err
	}

	var eslModel *models.ESLModel
	if l.PanelModel != "" && s.eslModelRepo != nil {
		eslModel, _ = s.eslModelRepo.GetByID(l.PanelModel)
	}

	cm := colorModeOverride
	if cm == "" && eslModel != nil {
		cm = eslModel.ColorMode
	}
	if cm == "" {
		cm = "BW"
	}

	raw, err := s.engine.RenderPreview(l, eslModel, cm)
	return raw, cm, err
}

// PreviewPNG renders the layout and returns a PNG-encoded image.
// data overrides preview_value fields (pass nil to use layout's preview_value).
// layoutConfig, when non-nil, overrides the saved layout_config (for live preview).
func (s *LayoutService) PreviewPNG(id string, data map[string]string, colorModeOverride string, layoutConfig []json.RawMessage) ([]byte, int, int, string, error) {
	l, err := s.repo.GetByID(id)
	if err != nil {
		return nil, 0, 0, "", err
	}

	// Override layout elements with the caller-supplied config (live editor state)
	if len(layoutConfig) > 0 {
		tmp := &models.Layout{}
		raw, _ := json.Marshal(map[string]interface{}{"layout_config": layoutConfig})
		if e := json.Unmarshal(raw, tmp); e == nil {
			l.LayoutConfig = tmp.LayoutConfig
		}
	}

	var eslModel *models.ESLModel
	if l.PanelModel != "" && s.eslModelRepo != nil {
		eslModel, _ = s.eslModelRepo.GetByID(l.PanelModel)
	}

	cm := colorModeOverride
	if cm == "" && eslModel != nil {
		cm = eslModel.ColorMode
	}
	if cm == "" {
		cm = "BW"
	}

	canvas, cm, err := s.engine.RenderCanvas(l, eslModel, data, cm)
	if err != nil {
		return nil, 0, 0, "", err
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, canvas); err != nil {
		return nil, 0, 0, "", err
	}
	return buf.Bytes(), l.Width, l.Height, cm, nil
}
