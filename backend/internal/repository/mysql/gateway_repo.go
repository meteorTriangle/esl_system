package mysql

import (
	"esl-backend/internal/config"
	"esl-backend/internal/models"
)

// GetAllGateways 取得所有網關
func GetAllGateways() ([]models.Gateway, error) {
	var gateways []models.Gateway
	err := config.DB.Find(&gateways).Error
	return gateways, err
}

// GetGatewayByID 根據 ID 取得網關
func GetGatewayByID(id string) (*models.Gateway, error) {
	var gateway models.Gateway
	err := config.DB.First(&gateway, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &gateway, nil
}

// CreateGateway 新增網關
func CreateGateway(gateway *models.Gateway) error {
	return config.DB.Create(gateway).Error
}

// UpdateGateway 更新網關
func UpdateGateway(gateway *models.Gateway) error {
	return config.DB.Save(gateway).Error
}

// DeleteGateway 刪除網關
func DeleteGateway(id string) error {
	return config.DB.Delete(&models.Gateway{}, "id = ?", id).Error
}
