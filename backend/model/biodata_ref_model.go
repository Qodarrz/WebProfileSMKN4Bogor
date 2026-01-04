// file: model/biodata_ref.go
package model

import "time"

const TableBiodataRef = "biodata_ref"

type BiodataRef struct {
	ID             int64     `json:"id"                  db:"id"`
	BiodataRefName string    `json:"biodata_ref_name"    db:"biodata_ref_name"`
	Status         bool      `json:"status"              db:"status"`
	CreatedAt      time.Time `json:"created_at"          db:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"          db:"updated_at"`
}
