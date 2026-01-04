package dto

type CreateMenuRequest struct {
	MenuCode string `json:"menu_code" validate:"required"`
	MenuName string `json:"menu_name" validate:"required"`
	MenuType string `json:"menu_type" validate:"required,oneof=main sub"`
	Status   bool   `json:"status"`
}

type UpdateMenuRequest struct {
	MenuName string `json:"menu_name" validate:"required"`
	MenuType string `json:"menu_type" validate:"required,oneof=main sub"`
	Status   bool   `json:"status"`
}

type MenuResponse struct {
	ID       int64  `json:"id"`
	MenuCode string `json:"menu_code"`
	MenuName string `json:"menu_name"`
	MenuType string `json:"menu_type"`
	Status   bool   `json:"status"`
}
