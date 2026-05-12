package mysql

import (
	"time"

	"esl_backend/internal/models"
	"esl_backend/internal/repository"

	"gorm.io/gorm"
)

type gatewayRepo struct{ db *gorm.DB }

func NewGatewayRepo(db *gorm.DB) repository.GatewayRepository { return &gatewayRepo{db: db} }

func (r *gatewayRepo) GetAll() ([]models.Gateway, error) {
	var list []models.Gateway
	return list, r.db.Find(&list).Error
}

func (r *gatewayRepo) GetByID(id string) (*models.Gateway, error) {
	var gw models.Gateway
	if err := r.db.First(&gw, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &gw, nil
}

func (r *gatewayRepo) Create(gw *models.Gateway) error { return r.db.Create(gw).Error }
func (r *gatewayRepo) Update(gw *models.Gateway) error { return r.db.Save(gw).Error }
func (r *gatewayRepo) Delete(id string) error {
	return r.db.Delete(&models.Gateway{}, "id = ?", id).Error
}

func (r *gatewayRepo) UpdateStatus(id string, status string, lastSeenAt *time.Time) error {
	return r.db.Model(&models.Gateway{}).Where("id = ?", id).
		Updates(map[string]interface{}{"status": status, "last_seen_at": lastSeenAt}).Error
}
