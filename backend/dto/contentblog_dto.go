package dto

// Create
type CreateContentBlogRequest struct {
	UserRoleID             int64   `json:"user_role_id" validate:"required"`
	LastUpdateByUserRoleID int64   `json:"last_update_by_user_role_id" validate:"required"`
	MenuRoleID             *int64  `json:"menu_role_id,omitempty"`
	Slug                   string  `json:"slug" validate:"required"`
	Title                  string  `json:"title" validate:"required"`
	Description            *string `json:"description,omitempty"`
	Content                string  `json:"content" validate:"required"`
	Tipe                   string  `json:"tipe" validate:"required"`
	Status                 bool    `json:"status"`
}

// Update
type UpdateContentBlogRequest struct {
	Title       *string `json:"title,omitempty"`
	Description *string `json:"description,omitempty"`
	Content     *string `json:"content,omitempty"`
	Tipe        *string `json:"tipe,omitempty"`
	Status      *bool   `json:"status,omitempty"`
}

// Response
type ContentBlogResponse struct {
	ID                     int64   `json:"id"`
	UserRoleID             int64   `json:"user_role_id"`
	LastUpdateByUserRoleID int64   `json:"last_update_by_user_role_id"`
	MenuRoleID             *int64  `json:"menu_role_id,omitempty"`
	Slug                   string  `json:"slug"`
	Title                  string  `json:"title"`
	Description            *string `json:"description,omitempty"`
	Content                string  `json:"content"`
	Tipe                   string  `json:"tipe"`
	Status                 bool    `json:"status"`
	CreatedAt              string  `json:"created_at"`
	UpdatedAt              string  `json:"updated_at"`
}
