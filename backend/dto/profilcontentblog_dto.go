package dto

// Create
type CreateProfileContentBlogRequest struct {
	MenuRoleID int64   `json:"menu_role_id" validate:"required"`
	Slug       string  `json:"slug" validate:"required"`
	Name       string  `json:"name" validate:"required"`
	Logo       *string `json:"logo,omitempty"`
	Content    string  `json:"content" validate:"required"`
	Tipe       string  `json:"tipe" validate:"required,oneof=major menu_code"`
	Order      int16   `json:"order" validate:"required"`
	Status     bool    `json:"status"`
}

// Update
type UpdateProfileContentBlogRequest struct {
	Slug    *string `json:"slug,omitempty"`
	Name    *string `json:"name,omitempty"`
	Logo    *string `json:"logo,omitempty"`
	Content *string `json:"content,omitempty"`
	Tipe    *string `json:"tipe,omitempty"`
	Order   *int16  `json:"order,omitempty"`
	Status  *bool   `json:"status,omitempty"`
}

// Response
type ProfileContentBlogResponse struct {
	ID         int64   `json:"id"`
	MenuRoleID int64   `json:"menu_role_id"`
	Slug       string  `json:"slug"`
	Name       string  `json:"name"`
	Logo       *string `json:"logo,omitempty"`
	Content    string  `json:"content"`
	Tipe       string  `json:"tipe"`
	Order      int16   `json:"order"`
	Status     bool    `json:"status"`
	CreatedAt  string  `json:"created_at"`
	UpdatedAt  string  `json:"updated_at"`
}
