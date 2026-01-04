package dto

type UserRoleRequest struct {
	UserID      string `json:"user_id" form:"user_id" validate:"required,uuid4"`
	UserLevelID string `json:"user_level_id" form:"user_level_id" validate:"required,uuid4"`
	Status      bool   `json:"status" form:"status"`
}
