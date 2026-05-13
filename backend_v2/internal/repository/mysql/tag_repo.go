package mysql

import (
	"esl_backend/internal/models"
	"esl_backend/internal/repository"

	"gorm.io/gorm"
)

type tagRepo struct{ db *gorm.DB }

func NewTagRepo(db *gorm.DB) repository.TagRepository { return &tagRepo{db: db} }

func (r *tagRepo) List(q repository.PageQuery) (repository.PageResult[models.Tag], error) {
	var list []models.Tag
	var total int64
	db := r.db.Model(&models.Tag{})
	if q.Search != "" {
		db = db.Where("mac_address LIKE ?", "%"+q.Search+"%")
	}
	db.Count(&total)
	err := db.Offset(q.Offset()).Limit(q.Limit()).Find(&list).Error
	return repository.PageResult[models.Tag]{Items: list, Total: total, Page: q.Page, PageSize: q.PageSize}, err
}

func (r *tagRepo) GetByMAC(mac string) (*models.Tag, error) {
	var t models.Tag
	if err := r.db.First(&t, "mac_address = ?", mac).Error; err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *tagRepo) Create(tag *models.Tag) error { return r.db.Create(tag).Error }
func (r *tagRepo) Update(tag *models.Tag) error { return r.db.Save(tag).Error }
func (r *tagRepo) Delete(mac string) error {
	return r.db.Delete(&models.Tag{}, "mac_address = ?", mac).Error
}

func (r *tagRepo) GetByGatewayID(gatewayID string) ([]models.Tag, error) {
	var list []models.Tag
	return list, r.db.Where("gateway_id = ?", gatewayID).Find(&list).Error
}

func (r *tagRepo) GetByProductID(productID string) ([]models.Tag, error) {
	var list []models.Tag
	return list, r.db.Where("product_id = ?", productID).Find(&list).Error
}

func (r *tagRepo) GetPendingTags() ([]models.Tag, error) {
	var list []models.Tag
	return list, r.db.Where("sync_status = ?", "pending").Find(&list).Error
}

func (r *tagRepo) UpdateSyncStatus(mac string, status string) error {
	return r.db.Model(&models.Tag{}).Where("mac_address = ?", mac).Update("sync_status", status).Error
}
