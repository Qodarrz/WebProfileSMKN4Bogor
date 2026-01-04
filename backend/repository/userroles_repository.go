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

type UserRoleRepositoryInterface interface {
	GetDaftarUserRoles(ctx context.Context) ([]model.UserRole, error)
	GetUserRoleByID(ctx context.Context, id string) (*model.UserRole, error)
	CreateUserRole(ctx context.Context, req *dto.UserRoleRequest) (*model.UserRole, error)
	UpdateUserRole(ctx context.Context, id string, req *dto.UserRoleRequest) (*model.UserRole, error)
	DeleteUserRole(ctx context.Context, id string) (*model.UserRole, error)
}

type userRoleRepository struct {
	db *sql.DB
}

func InitUserRoleRepository(db *sql.DB) UserRoleRepositoryInterface {
	return &userRoleRepository{db: db}
}

func (r *userRoleRepository) GetDaftarUserRoles(ctx context.Context) ([]model.UserRole, error) {
	query := fmt.Sprintf(`
		SELECT ur.id, ur.user_id, ur.user_level_id, ur.status, ur.created_at, ur.updated_at,
		       u.id, u.username, u.email, u.email_verified_at, u.phone_number, u.phone_number_verified_at, u.status, u.created_at, u.updated_at,
		       ul.id, ul.user_level_name, ul.status, ul.biodata_ref_id, ul.app_id, ul.created_at, ul.updated_at
		FROM %s ur
		LEFT JOIN %s u ON ur.user_id = u.id
		LEFT JOIN %s ul ON ur.user_level_id = ul.id
		ORDER BY ur.created_at DESC
	`, model.TableUserRole, model.TableUser, model.TableUserLevel)

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var roles []model.UserRole
	for rows.Next() {
		var role model.UserRole
		var user model.User
		var level model.UserLevel

		err := rows.Scan(
			&role.ID,
			&role.UserID,
			&role.UserLevelID,
			&role.Status,
			&role.CreatedAt,
			&role.UpdatedAt,
			&user.ID,
			&user.Username,
			&user.Email,
			&user.EmailVerifiedAt,
			&user.PhoneNumber,
			&user.PhoneNumberVerifiedAt,
			&user.Status,
			&user.CreatedAt,
			&user.UpdatedAt,
			&level.ID,
			&level.UserLevelName,
			&level.Status,
			&level.BiodataRefID,
			&level.AppID,
			&level.CreatedAt,
			&level.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		role.User = &user
		role.UserLevel = &level
		roles = append(roles, role)
	}

	return roles, nil
}

func (r *userRoleRepository) GetUserRoleByID(ctx context.Context, id string) (*model.UserRole, error) {
	query := fmt.Sprintf(`
		SELECT ur.id, ur.user_id, ur.user_level_id, ur.status, ur.created_at, ur.updated_at,
		       u.id, u.username, u.email, u.email_verified_at, u.phone_number, u.phone_number_verified_at, u.status, u.created_at, u.updated_at,
		       ul.id, ul.user_level_name, ul.status, ul.biodata_ref_id, ul.app_id, ul.created_at, ul.updated_at
		FROM %s ur
		LEFT JOIN %s u ON ur.user_id = u.id
		LEFT JOIN %s ul ON ur.user_level_id = ul.id
		WHERE ur.id = $1
		LIMIT 1
	`, model.TableUserRole, model.TableUser, model.TableUserLevel)

	var role model.UserRole
	var user model.User
	var level model.UserLevel

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&role.ID,
		&role.UserID,
		&role.UserLevelID,
		&role.Status,
		&role.CreatedAt,
		&role.UpdatedAt,
		&user.ID,
		&user.Username,
		&user.Email,
		&user.EmailVerifiedAt,
		&user.PhoneNumber,
		&user.PhoneNumberVerifiedAt,
		&user.Status,
		&user.CreatedAt,
		&user.UpdatedAt,
		&level.ID,
		&level.UserLevelName,
		&level.Status,
		&level.BiodataRefID,
		&level.AppID,
		&level.CreatedAt,
		&level.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("user role dengan ID %s tidak ditemukan", id)
		}
		return nil, err
	}

	role.User = &user
	role.UserLevel = &level
	return &role, nil
}

func (r *userRoleRepository) CreateUserRole(ctx context.Context, req *dto.UserRoleRequest) (*model.UserRole, error) {
	roleID := uuid.New().String()
	now := time.Now()

	query := fmt.Sprintf(`
		INSERT INTO %s (id, user_id, user_level_id, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $5)
		RETURNING id, user_id, user_level_id, status, created_at, updated_at
	`, model.TableUserRole)

	var role model.UserRole
	err := r.db.QueryRowContext(ctx, query,
		roleID,
		req.UserID,
		req.UserLevelID,
		req.Status,
		now,
	).Scan(
		&role.ID,
		&role.UserID,
		&role.UserLevelID,
		&role.Status,
		&role.CreatedAt,
		&role.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &role, nil
}

func (r *userRoleRepository) UpdateUserRole(ctx context.Context, id string, req *dto.UserRoleRequest) (*model.UserRole, error) {
	query := fmt.Sprintf(`
		UPDATE %s
		SET user_id = $1,
			user_level_id = $2,
			status = $3,
			updated_at = $4
		WHERE id = $5
		RETURNING id, user_id, user_level_id, status, created_at, updated_at
	`, model.TableUserRole)

	var role model.UserRole
	err := r.db.QueryRowContext(ctx, query,
		req.UserID,
		req.UserLevelID,
		req.Status,
		time.Now(),
		id,
	).Scan(
		&role.ID,
		&role.UserID,
		&role.UserLevelID,
		&role.Status,
		&role.CreatedAt,
		&role.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("user role dengan ID %s tidak ditemukan", id)
		}
		return nil, err
	}

	return &role, nil
}

func (r *userRoleRepository) DeleteUserRole(ctx context.Context, id string) (*model.UserRole, error) {
	role, err := r.GetUserRoleByID(ctx, id)
	if err != nil {
		return nil, err
	}

	query := fmt.Sprintf(`DELETE FROM %s WHERE id = $1`, model.TableUserRole)
	_, err = r.db.ExecContext(ctx, query, id)
	if err != nil {
		return nil, err
	}

	return role, nil
}
