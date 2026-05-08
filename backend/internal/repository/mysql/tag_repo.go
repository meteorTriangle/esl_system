package mysql

import (
	"esl-backend/internal/config"
	"esl-backend/internal/models"
)

// GetAllTags 取得所有標籤
func GetAllTags() ([]models.Tag, error) {
	var tags []models.Tag
	err := config.DB.Find(&tags).Error
	return tags, err
}

// GetTagByMAC 根據 MAC 地址取得標籤
func GetTagByMAC(macAddress string) (*models.Tag, error) {
	var tag models.Tag
	err := config.DB.First(&tag, "mac_address = ?", macAddress).Error
	if err != nil {
		return nil, err
	}
	return &tag, nil
}

// CreateTag 新增標籤 (或綁定新標籤)
func CreateTag(tag *models.Tag) error {
	return config.DB.Create(tag).Error
}

// UpdateTag 更新標籤資訊 (如綁定商品、模板變更等)
func UpdateTag(tag *models.Tag) error {
	return config.DB.Save(tag).Error
}

// DeleteTag 刪除標籤
func DeleteTag(macAddress string) error {
	return config.DB.Delete(&models.Tag{}, "mac_address = ?", macAddress).Error
}

// GetTagsByGateway 取得特定網關下的所有標籤
func GetTagsByGateway(gatewayID string) ([]models.Tag, error) {
	var tags []models.Tag
	err := config.DB.Where("gateway_id = ?", gatewayID).Find(&tags).Error
	return tags, err
}

// GetTagsByProductID 取得綁定特定商品的所有標籤
func GetTagsByProductID(productID string) ([]models.Tag, error) {
	var tags []models.Tag
	err := config.DB.Where("product_id = ?", productID).Find(&tags).Error
	return tags, err
}
