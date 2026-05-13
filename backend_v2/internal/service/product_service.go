package service

import (
	"fmt"
	"time"

	"esl_backend/internal/models"
	"esl_backend/internal/models/dto"
	"esl_backend/internal/repository"
)

type ProductService struct {
	productRepo repository.ProductRepository
	tagRepo     repository.TagRepository
	wsManager   *WSManager
}

func NewProductService(
	productRepo repository.ProductRepository,
	tagRepo repository.TagRepository,
	wsManager *WSManager,
) *ProductService {
	return &ProductService{productRepo: productRepo, tagRepo: tagRepo, wsManager: wsManager}
}

func (s *ProductService) List(q repository.PageQuery) (repository.PageResult[models.Product], error) {
	return s.productRepo.List(q)
}

func (s *ProductService) GetByID(id int) (*models.Product, error) {
	return s.productRepo.GetByID(id)
}

func sanitizeJSON(s string) string {
	if s == "" {
		return "null"
	}
	return s
}

func (s *ProductService) Create(req *dto.CreateProductRequest) (*models.Product, error) {
	p := &models.Product{
		Name:              req.Name,
		Description:       req.Description,
		Price:             req.Price,
		OriginalPrice:     req.OriginalPrice,
		DiscountPatternID: sanitizeJSON(req.DiscountPatternID),
		Barcode:           req.Barcode,
		StockStatus:       req.StockStatus,
		ExtraData:         sanitizeJSON(req.ExtraData),
		CreatedAt:         time.Now(),
		UpdatedAt:         time.Now(),
	}
	if p.StockStatus == "" {
		p.StockStatus = "sufficient"
	}
	return p, s.productRepo.Create(p)
}

func (s *ProductService) Update(id int, req *dto.UpdateProductRequest) (*models.Product, error) {
	p, err := s.productRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	// 记录价格是否变化
	priceChanged := false
	oldPrice := p.Price

	if req.Name != nil {
		p.Name = *req.Name
	}
	if req.Description != nil {
		p.Description = *req.Description
	}
	if req.Price != nil {
		if *req.Price != oldPrice {
			priceChanged = true
		}
		p.Price = *req.Price
	}
	if req.OriginalPrice != nil {
		p.OriginalPrice = *req.OriginalPrice
	}
	if req.DiscountPatternID != nil {
		p.DiscountPatternID = sanitizeJSON(*req.DiscountPatternID)
	}
	if req.Barcode != nil {
		p.Barcode = *req.Barcode
	}
	if req.StockStatus != nil {
		p.StockStatus = *req.StockStatus
	}
	if req.ExtraData != nil {
		p.ExtraData = sanitizeJSON(*req.ExtraData)
	}
	p.UpdatedAt = time.Now()

	// 更新产品
	if err := s.productRepo.Update(p); err != nil {
		return nil, err
	}

	// 如果价格变化，触发关联 Tag 更新
	if priceChanged {
		s.triggerTagRefresh(id)
	}

	return p, nil
}

// triggerTagRefresh 将关联产品的所有 Tag 设为待同步状态
func (s *ProductService) triggerTagRefresh(productID int) {
	// 将 int 转为 string（因为 Tag.ProductID 是 *string）
	productIDStr := fmt.Sprintf("%d", productID)
	tags, err := s.tagRepo.GetByProductID(productIDStr)
	if err != nil {
		// 记录错误但不中断主流程
		return
	}

	for _, tag := range tags {
		tag.SyncStatus = "pending"
		s.tagRepo.Update(&tag)
	}
}

func (s *ProductService) Delete(id int) error { return s.productRepo.Delete(id) }
