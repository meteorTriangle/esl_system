package service

import (
	"os"

	"esl_backend/internal/models/dto"
	"esl_backend/internal/repository"
)

type FontService struct {
	repo repository.FontFileRepository
}

func NewFontService(repo repository.FontFileRepository) *FontService {
	return &FontService{repo: repo}
}

func (s *FontService) List() ([]dto.FontInfo, error) {
	names, err := s.repo.List()
	if err != nil {
		return nil, err
	}
	var infos []dto.FontInfo
	if infos == nil {
		infos = []dto.FontInfo{}
	}
	for _, name := range names {
		path, err := s.repo.GetPath(name)
		if err != nil {
			continue
		}
		fi, err := os.Stat(path)
		if err != nil {
			continue
		}
		infos = append(infos, dto.FontInfo{
			Filename:  name,
			SizeBytes: fi.Size(),
			UpdatedAt: fi.ModTime().Format("2006-01-02T15:04:05Z"),
		})
	}
	return infos, nil
}

func (s *FontService) Upload(name string, data []byte) error { return s.repo.Save(name, data) }
func (s *FontService) Download(name string) ([]byte, error)  { return s.repo.GetBytes(name) }
func (s *FontService) Delete(name string) error              { return s.repo.Delete(name) }
func (s *FontService) GetPath(name string) (string, error)   { return s.repo.GetPath(name) }
