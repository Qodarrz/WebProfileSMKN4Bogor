package dto

import "time"

type RoleRequest struct {
	BiodataRefID  uint64 `json:"biodata_ref_id" form:"biodata_ref_id" validate:"required"`
	AppID         uint64 `json:"app_id" form:"app_id" validate:"required"`
	UserLevelName string `json:"user_level_name" form:"user_level_name" validate:"required,min=3,max=255"`
	Status        bool   `json:"status" form:"status" validate:"required"`
}

type RoleResponse struct {
	ID            string    `json:"id"`
	BiodataRefID  uint64    `json:"biodata_ref_id"`
	AppID         uint64    `json:"app_id"`
	UserLevelName string    `json:"user_level_name"`
	Status        bool      `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}
