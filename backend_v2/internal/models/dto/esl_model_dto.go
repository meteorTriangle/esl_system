package dto

type CreateESLModelRequest struct {
	ID        string `json:"id"         binding:"required"`
	Name      string `json:"name"       binding:"required"`
	Width     int    `json:"width"      binding:"required,gt=0"`
	Height    int    `json:"height"     binding:"required,gt=0"`
	ColorMode string `json:"color_mode" binding:"required"`
	PanelSize string `json:"panel_size" binding:"required"`
}

type UpdateESLModelRequest struct {
	Name      *string `json:"name"`
	Width     *int    `json:"width"      binding:"omitempty,gt=0"`
	Height    *int    `json:"height"     binding:"omitempty,gt=0"`
	ColorMode *string `json:"color_mode"`
	PanelSize *string `json:"panel_size"`
}
