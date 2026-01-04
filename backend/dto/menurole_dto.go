package dto

type CreateMenuRoleRequest struct {
	MenuID         int64   `json:"menu_id" validate:"required"`
	UserLevelID    string  `json:"user_level_id" validate:"required"`
	ParentMenuCode *string `json:"parent_menu_code"`
	MenuIcon       *string `json:"menu_icon"`
	MenuURL        *string `json:"menu_url"`
	RoleView       bool    `json:"role_view"`
	RoleCreate     bool    `json:"role_create"`
	RoleUpdate     bool    `json:"role_update"`
	RoleDelete     bool    `json:"role_delete"`
	RoleOrder      int16   `json:"role_order"`
	Status         bool    `json:"status"`
}

type UpdateMenuRoleRequest struct {
	ParentMenuCode *string `json:"parent_menu_code"`
	MenuIcon       *string `json:"menu_icon"`
	MenuURL        *string `json:"menu_url"`
	RoleView       bool    `json:"role_view"`
	RoleCreate     bool    `json:"role_create"`
	RoleUpdate     bool    `json:"role_update"`
	RoleDelete     bool    `json:"role_delete"`
	RoleOrder      int16   `json:"role_order"`
	Status         bool    `json:"status"`
}

type MenuRoleResponse struct {
	ID             int64   `json:"id"`
	MenuID         int64   `json:"menu_id"`
	UserLevelID    string  `json:"user_level_id"`
	ParentMenuCode *string `json:"parent_menu_code,omitempty"`
	MenuIcon       *string `json:"menu_icon,omitempty"`
	MenuURL        *string `json:"menu_url,omitempty"`
	RoleView       bool    `json:"role_view"`
	RoleCreate     bool    `json:"role_create"`
	RoleUpdate     bool    `json:"role_update"`
	RoleDelete     bool    `json:"role_delete"`
	RoleOrder      int16   `json:"role_order"`
	Status         bool    `json:"status"`
}
