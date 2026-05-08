package mysql

import (
	"esl-backend/internal/config"
	"esl-backend/internal/models"
)

// GetAllProducts 取得所有商品
func GetAllProducts() ([]models.Product, error) {
	var products []models.Product
	err := config.DB.Find(&products).Error
	return products, err
}

// GetProductByID 取得單一商品
func GetProductByID(id string) (*models.Product, error) {
	var product models.Product
	err := config.DB.First(&product, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &product, nil
}

// CreateProduct 新增商品
func CreateProduct(product *models.Product) error {
	return config.DB.Create(product).Error
}

// UpdateProduct 更新商品資訊
func UpdateProduct(product *models.Product) error {
	return config.DB.Save(product).Error
}

// DeleteProduct 刪除商品
func DeleteProduct(id string) error {
	return config.DB.Delete(&models.Product{}, "id = ?", id).Error
}
