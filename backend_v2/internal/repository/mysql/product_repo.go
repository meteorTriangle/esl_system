package mysql

import (
	"esl_backend/internal/models"
	"esl_backend/internal/repository"

	"gorm.io/gorm"
)

type productRepo struct{ db *gorm.DB }

func NewProductRepo(db *gorm.DB) repository.ProductRepository { return &productRepo{db: db} }

func (r *productRepo) List(q repository.PageQuery) (repository.PageResult[models.Product], error) {
	var list []models.Product
	var total int64
	db := r.db.Model(&models.Product{})
	if q.Search != "" {
		db = db.Where("name LIKE ? OR barcode LIKE ?", "%"+q.Search+"%", "%"+q.Search+"%")
	}
	db.Count(&total)
	err := db.Offset(q.Offset()).Limit(q.Limit()).Find(&list).Error
	return repository.PageResult[models.Product]{Items: list, Total: total, Page: q.Page, PageSize: q.PageSize}, err
}

func (r *productRepo) GetByID(id int) (*models.Product, error) {
	var p models.Product
	if err := r.db.First(&p, id).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *productRepo) Create(p *models.Product) error { return r.db.Create(p).Error }
func (r *productRepo) Update(p *models.Product) error { return r.db.Save(p).Error }
func (r *productRepo) Delete(id int) error            { return r.db.Delete(&models.Product{}, id).Error }
