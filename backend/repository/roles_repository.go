package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/muhammadridwansurya/api-go/dto"
	"github.com/muhammadridwansurya/api-go/model"
)

type RolesRepositoryInterface interface {
	GetDaftarRoles(ctx context.Context) ([]model.UserLevel, error)
	GetRoleByID(ctx context.Context, id string) (*model.UserLevel, error)
	CreateRole(ctx context.Context, req *dto.RoleRequest) (*model.UserLevel, error)
	UpdateRole(ctx context.Context, id string, req *dto.RoleRequest) (*model.UserLevel, error)
	DeleteRole(ctx context.Context, id string) (*model.UserLevel, error)
}

type rolesRepository struct {
	db *sql.DB
}

func InitRolesRepository(db *sql.DB) RolesRepositoryInterface {
	return &rolesRepository{db: db}
}

func (r *rolesRepository) GetDaftarRoles(ctx context.Context) ([]model.UserLevel, error) {
	query := fmt.Sprintf(`
		SELECT id, biodata_ref_id, app_id, user_level_name, status, created_at, updated_at
		FROM %s
		ORDER BY created_at DESC
	`, model.TableUserLevel)

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var roles []model.UserLevel
	for rows.Next() {
		var role model.UserLevel
		if err := rows.Scan(
			&role.ID,
			&role.BiodataRefID,
			&role.AppID,
			&role.UserLevelName,
			&role.Status,
			&role.CreatedAt,
			&role.UpdatedAt,
		); err != nil {
			return nil, err
		}
		roles = append(roles, role)
	}

	return roles, nil
}

func (r *rolesRepository) GetRoleByID(ctx context.Context, id string) (*model.UserLevel, error) {
	query := fmt.Sprintf(`
		SELECT id, biodata_ref_id, app_id, user_level_name, status, created_at, updated_at
		FROM %s
		WHERE id = $1
		LIMIT 1
	`, model.TableUserLevel)

	var role model.UserLevel
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&role.ID,
		&role.BiodataRefID,
		&role.AppID,
		&role.UserLevelName,
		&role.Status,
		&role.CreatedAt,
		&role.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("role dengan ID %s tidak ditemukan", id)
		}
		return nil, err
	}

	return &role, nil
}

func (r *rolesRepository) CreateRole(ctx context.Context, req *dto.RoleRequest) (*model.UserLevel, error) {
	roleID := uuid.New().String()

	query := fmt.Sprintf(`
		INSERT INTO %s (id, biodata_ref_id, app_id, user_level_name, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $6)
		RETURNING id, biodata_ref_id, app_id, user_level_name, status, created_at, updated_at
	`, model.TableUserLevel)

	var role model.UserLevel
	now := time.Now()
	err := r.db.QueryRowContext(ctx, query,
		roleID,
		req.BiodataRefID,
		req.AppID,
		req.UserLevelName,
		req.Status,
		now,
	).Scan(
		&role.ID,
		&role.BiodataRefID,
		&role.AppID,
		&role.UserLevelName,
		&role.Status,
		&role.CreatedAt,
		&role.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &role, nil
}

func (r *rolesRepository) UpdateRole(ctx context.Context, id string, req *dto.RoleRequest) (*model.UserLevel, error) {
	query := fmt.Sprintf(`
		UPDATE %s
		SET biodata_ref_id = $1,
			app_id = $2,
			user_level_name = $3,
			status = $4,
			updated_at = $5
		WHERE id = $6
		RETURNING id, biodata_ref_id, app_id, user_level_name, status, created_at, updated_at
	`, model.TableUserLevel)

	var role model.UserLevel
	err := r.db.QueryRowContext(ctx, query,
		req.BiodataRefID,
		req.AppID,
		req.UserLevelName,
		req.Status,
		time.Now(),
		id,
	).Scan(
		&role.ID,
		&role.BiodataRefID,
		&role.AppID,
		&role.UserLevelName,
		&role.Status,
		&role.CreatedAt,
		&role.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("role dengan ID %s tidak ditemukan", id)
		}
		return nil, err
	}

	return &role, nil
}

func (r *rolesRepository) DeleteRole(ctx context.Context, id string) (*model.UserLevel, error) {
	role, err := r.GetRoleByID(ctx, id)
	if err != nil {
		return nil, err
	}

	query := fmt.Sprintf(`DELETE FROM %s WHERE id = $1`, model.TableUserLevel)
	_, err = r.db.ExecContext(ctx, query, id)
	if err != nil {
		return nil, err
	}

	return role, nil
}
