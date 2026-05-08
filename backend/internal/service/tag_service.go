package service

import (
	"esl-backend/internal/models"
	"esl-backend/internal/repository/mysql"
)

type CreateTagReq struct {
MacAddress string  `json:"mac_address" binding:"required"`
GatewayID  string  `json:"gateway_id" binding:"required"`
TemplateID string  `json:"template_id" binding:"required"`
ProductID  *string `json:"product_id"`
ScreenSize string  `json:"screen_size" binding:"required"`
ColorType  string  `json:"color_type" binding:"required"`
}

type UpdateTagReq struct {
TemplateID string  `json:"template_id"`
ProductID  *string `json:"product_id"`
GatewayID  string  `json:"gateway_id"`
}

func GetAllTags() ([]models.Tag, error) {
return mysql.GetAllTags()
}

func GetTagByMAC(mac string) (*models.Tag, error) {
return mysql.GetTagByMAC(mac)
}

func CreateTag(req CreateTagReq) (*models.Tag, error) {
tag := &models.Tag{
MacAddress: req.MacAddress,
GatewayID:  req.GatewayID,
TemplateID: req.TemplateID,
ProductID:  req.ProductID,
ScreenSize: req.ScreenSize,
ColorType:  req.ColorType,
SyncStatus: "pending",
}

err := mysql.CreateTag(tag)
if err != nil {
return nil, err
}

return tag, nil
}

func UpdateTag(mac string, req UpdateTagReq) (*models.Tag, error) {
tag, err := mysql.GetTagByMAC(mac)
if err != nil {
return nil, err
}

if req.TemplateID != "" {
tag.TemplateID = req.TemplateID
}
if req.ProductID != nil {
tag.ProductID = req.ProductID
}
if req.GatewayID != "" {
tag.GatewayID = req.GatewayID
}

tag.SyncStatus = "pending"

err = mysql.UpdateTag(tag)
if err != nil {
return nil, err
}

return tag, nil
}

func DeleteTag(mac string) error {
return mysql.DeleteTag(mac)
}

// getScreenResolution 根據 ScreenSize 對應常見的電子紙解析度
func getScreenResolution(size string) (int, int) {
switch size {
case "1.54":
return 200, 200
case "2.13":
return 250, 122
case "2.66":
return 152, 296
case "2.9":
return 296, 128
case "4.2":
return 400, 300
case "5.83":
return 648, 480
case "7.5":
return 800, 480
default:
// 預設 2.9 吋
return 296, 128
}
}

// RefreshTag 手動觸發更新特定標籤畫面
func RefreshTag(mac string) error {
tag, err := mysql.GetTagByMAC(mac)
if err != nil {
return err
}

var product *models.Product
if tag.ProductID != nil && *tag.ProductID != "" {
product, _ = mysql.GetProductByID(*tag.ProductID)
}

width, height := getScreenResolution(tag.ScreenSize)

var colorMode byte = 1 // Black & White
if tag.ColorType == "bwr" {
colorMode = 2 // Black, White & Red
}

imageBase64 := generateProductImage(width, height, colorMode, product)

return SendRefreshCommandToTag(mac, width, height, colorMode, imageBase64)
}
