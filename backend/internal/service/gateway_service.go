package service

import (
	"esl-backend/internal/models"
	"esl-backend/internal/repository/mysql"
	"time"

	"github.com/google/uuid"
)

type CreateGatewayReq struct {
	Name      string `json:"name" binding:"required"`
	IPAddress string `json:"ip_address" binding:"required"`
}

type UpdateGatewayReq struct {
	Name      string `json:"name"`
	IPAddress string `json:"ip_address"`
	Status    string `json:"status"`
}

func GetAllGateways() ([]models.Gateway, error) {
	return mysql.GetAllGateways()
}

func GetGatewayByID(id string) (*models.Gateway, error) {
	return mysql.GetGatewayByID(id)
}

func CreateGateway(req CreateGatewayReq) (*models.Gateway, error) {
	gateway := &models.Gateway{
		ID:        uuid.New().String(),
		Name:      req.Name,
		IPAddress: req.IPAddress,
		Status:    "offline", // 預設為離線
		CreatedAt: time.Now(),
	}

	err := mysql.CreateGateway(gateway)
	if err != nil {
		return nil, err
	}

	return gateway, nil
}

func UpdateGateway(id string, req UpdateGatewayReq) (*models.Gateway, error) {
	// 先檢查是否存在
	gateway, err := mysql.GetGatewayByID(id)
	if err != nil {
		return nil, err
	}

	// 根據 Request 更新欄位
	if req.Name != "" {
		gateway.Name = req.Name
	}
	if req.IPAddress != "" {
		gateway.IPAddress = req.IPAddress
	}
	if req.Status != "" {
		gateway.Status = req.Status
	}

	err = mysql.UpdateGateway(gateway)
	if err != nil {
		return nil, err
	}

	return gateway, nil
}

func DeleteGateway(id string) error {
	return mysql.DeleteGateway(id)
}
