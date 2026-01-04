// file: model/app.go
package model

import "time"

const TableApp = "app"

type App struct {
	ID        int64     `json:"id"         db:"id"`
	AppName   string    `json:"app_name"   db:"app_name"`
	Desc      string    `json:"desc"       db:"desc"`
	Status    bool      `json:"status"     db:"status"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}
