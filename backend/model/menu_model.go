package model

import "time"

const TableMenu = "menu"

type MenuType string

const (
	MenuTypeMain MenuType = "main"
	MenuTypeSub  MenuType = "sub"
)

type Menu struct {
	ID        int64     `json:"id"         db:"id"         `
	MenuCode  string    `json:"menu_code"  db:"menu_code"  `
	MenuName  string    `json:"menu_name"  db:"menu_name"  `
	MenuType  MenuType  `json:"menu_type"  db:"menu_type"  `
	Status    bool      `json:"status"     db:"status"     `
	CreatedAt time.Time `json:"created_at" db:"created_at" `
	UpdatedAt time.Time `json:"updated_at" db:"updated_at" `
}
