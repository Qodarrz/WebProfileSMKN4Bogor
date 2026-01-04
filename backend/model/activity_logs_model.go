package model

import (
	"net"
	"time"
)

const TableActivityLog = "activity_logs"

type ActivityLog struct {
	ID           string    `json:"id"            db:"id"`
	UserRoleID   string    `json:"user_role_id"  db:"user_role_id"`
	Activity     string    `json:"activity"      db:"activity"`
	Description  *string   `json:"description,omitempty" db:"description"`
	IPAddress    *net.IP   `json:"ip_address,omitempty" db:"ip_address"`
	UserAgent    *string   `json:"user_agent,omitempty" db:"user_agent"`
	ActivityTime time.Time `json:"activity_time" db:"activity_time"`
}
