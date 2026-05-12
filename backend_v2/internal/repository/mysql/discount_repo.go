package mysql

import (
	"esl_backend/internal/models"
	"esl_backend/internal/repository"

	"gorm.io/gorm"
)

type discountRepo struct{ db *gorm.DB }

func NewDiscountRepo(db *gorm.DB) repository.DiscountPatternRepository { return &discountRepo{db: db} }

func (r *discountRepo) List(q repository.PageQuery) (repository.PageResult[models.DiscountPattern], error) {
	var list []models.DiscountPattern
	var total int64
	db := r.db.Model(&models.DiscountPattern{})
	if q.Search != "" {
		db = db.Where("name LIKE ?", "%"+q.Search+"%")
	}
	db.Count(&total)
	err := db.Offset(q.Offset()).Limit(q.Limit()).Find(&list).Error
	return repository.PageResult[models.DiscountPattern]{Items: list, Total: total, Page: q.Page, PageSize: q.PageSize}, err
}

func (r *discountRepo) GetByID(id string) (*models.DiscountPattern, error) {
	var p models.DiscountPattern
	if err := r.db.First(&p, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *discountRepo) Create(p *models.DiscountPattern) error { return r.db.Create(p).Error }
func (r *discountRepo) Update(p *models.DiscountPattern) error { return r.db.Save(p).Error }
func (r *discountRepo) Delete(id string) error {
	return r.db.Delete(&models.DiscountPattern{}, "id = ?", id).Error
}
