package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/muhammadridwansurya/api-go/model"
)

type ActivityLogsRepositoryInterface interface {
	GetActivityLogs(ctx context.Context) ([]*model.ActivityLog, error)
	InsertActivityLog(ctx context.Context, log *model.ActivityLog) error
}

type activitylogsRepository struct {
	db *sql.DB
}

func InitActivityLogsRepository(db *sql.DB) ActivityLogsRepositoryInterface {
	return &activitylogsRepository{db: db}
}

func (r *activitylogsRepository) GetActivityLogs(ctx context.Context) ([]*model.ActivityLog, error) {
	query := fmt.Sprintf(`
        SELECT id, user_role_id, activity, description, ip_address, user_agent, activity_time
        FROM %s
        ORDER BY activity_time DESC
    `, model.TableActivityLog)

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil activity logs: %w", err)
	}
	defer rows.Close()

	var logs []*model.ActivityLog

	for rows.Next() {
		var log model.ActivityLog
		if err := rows.Scan(
			&log.ID,
			&log.UserRoleID,
			&log.Activity,
			&log.Description,
			&log.IPAddress,
			&log.UserAgent,
			&log.ActivityTime,
		); err != nil {
			return nil, fmt.Errorf("gagal membaca activity log: %w", err)
		}
		logs = append(logs, &log)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("terjadi kesalahan saat membaca baris data: %w", err)
	}

	return logs, nil
}

func (r *activitylogsRepository) InsertActivityLog(ctx context.Context, log *model.ActivityLog) error {
	query := fmt.Sprintf(`
		INSERT INTO %s (user_role_id, activity, description, ip_address, user_agent, activity_time)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, model.TableActivityLog)

	var ipStr *string
	if log.IPAddress != nil {
		ip := log.IPAddress.String()
		ipStr = &ip
	}

	_, err := r.db.ExecContext(ctx, query,
		log.UserRoleID,
		log.Activity,
		log.Description,
		ipStr,
		log.UserAgent,
		log.ActivityTime,
	)

	if err != nil {
		fmt.Printf("Gagal menyisipkan activity log: %v\n", err)
		return fmt.Errorf("gagal menyisipkan activity log: %w", err)
	}

	fmt.Println("Berhasil menyisipkan activity log.")
	return nil
}
