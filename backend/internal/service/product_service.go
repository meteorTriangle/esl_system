package service

import (
	"esl-backend/internal/models"
	"esl-backend/internal/repository/mysql"
	"log"
)

type CreateProductReq struct {
	ID            string   `json:"id" binding:"required"`
	Name          string   `json:"name" binding:"required"`
	Price         float64  `json:"price" binding:"required"`
	OriginalPrice *float64 `json:"original_price"`
	Barcode       string   `json:"barcode"`
}

type UpdateProductReq struct {
	Name          string   `json:"name"`
	Price         *float64 `json:"price"` // Pointer to check if it's provided
	OriginalPrice *float64 `json:"original_price"`
	Barcode       string   `json:"barcode"`
	StockStatus   string   `json:"stock_status"`
}

func GetAllProducts() ([]models.Product, error) {
	return mysql.GetAllProducts()
}

func GetProductByID(id string) (*models.Product, error) {
	return mysql.GetProductByID(id)
}

func CreateProduct(req CreateProductReq) (*models.Product, error) {
	product := &models.Product{
		ID:            req.ID,
		Name:          req.Name,
		Price:         req.Price,
		OriginalPrice: req.OriginalPrice,
		Barcode:       req.Barcode,
		ExtraData:     "{}", // default to empty JSON object
	}

	err := mysql.CreateProduct(product)
	if err != nil {
		return nil, err
	}

	return product, nil
}

func UpdateProduct(id string, req UpdateProductReq) (*models.Product, error) {
	product, err := mysql.GetProductByID(id)
	if err != nil {
		return nil, err
	}

	priceChanged := false

	if req.Name != "" {
		product.Name = req.Name
	}
	if req.Price != nil {
		if product.Price != *req.Price {
			priceChanged = true
		}
		product.Price = *req.Price
	}
	if req.OriginalPrice != nil {
		product.OriginalPrice = req.OriginalPrice
	}
	if req.Barcode != "" {
		product.Barcode = req.Barcode
	}
	if req.StockStatus != "" {
		product.StockStatus = req.StockStatus
	}

	err = mysql.UpdateProduct(product)
	if err != nil {
		return nil, err
	}

	// 自動同步：如果價格更動，觸發該商品對應之所有標籤更新畫面
	if priceChanged {
		triggerTagsUpdateForProduct(id)
	}

	return product, nil
}

func triggerTagsUpdateForProduct(productID string) {
	tags, err := mysql.GetTagsByProductID(productID)
	if err != nil {
		log.Printf("Failed to get tags for product %s: %v", productID, err)
		return
	}

	for _, tag := range tags {
		go func(mac string) {
			log.Printf("Product %s price changed. Triggering auto-refresh for tag %s", productID, mac)
			if err := RefreshTag(mac); err != nil {
				log.Printf("Failed to auto-refresh tag %s: %v", mac, err)
			}
		}(tag.MacAddress)
	}
}

func DeleteProduct(id string) error {
	return mysql.DeleteProduct(id)
}
