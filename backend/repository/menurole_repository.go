package repository

import (
	"context"
	"database/sql"

	"github.com/muhammadridwansurya/api-go/model"
)

type MenuRoleRepository interface {
	Create(ctx context.Context, role *model.MenuRole) error
	Update(ctx context.Context, role *model.MenuRole) error
	FindByID(ctx context.Context, id int64) (*model.MenuRole, error)
	FindAll(ctx context.Context) ([]model.MenuRole, error)
	Delete(ctx context.Context, id int64) error
}

type menuRoleRepository struct {
	db *sql.DB
}

func InitMenuRoleRepository(db *sql.DB) MenuRoleRepository {
	return &menuRoleRepository{db: db}
}

func (r *menuRoleRepository) Create(ctx context.Context, role *model.MenuRole) error {
	query := `INSERT INTO menu_role 
	(menu_id, user_level_id, parent_menu_code, menu_icon, menu_url, role_view, role_create, role_update, role_delete, role_order, status, created_at, updated_at) 
	VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,now(),now()) RETURNING id`

	return r.db.QueryRowContext(ctx, query,
		role.MenuID, role.UserLevelID, role.ParentMenuCode, role.MenuIcon, role.MenuURL,
		role.RoleView, role.RoleCreate, role.RoleUpdate, role.RoleDelete, role.RoleOrder, role.Status,
	).Scan(&role.ID)
}

func (r *menuRoleRepository) Update(ctx context.Context, role *model.MenuRole) error {
	query := `UPDATE menu_role SET 
		parent_menu_code=$1, menu_icon=$2, menu_url=$3, 
		role_view=$4, role_create=$5, role_update=$6, role_delete=$7, role_order=$8, status=$9, updated_at=now() 
		WHERE id=$10`
	_, err := r.db.ExecContext(ctx, query,
		role.ParentMenuCode, role.MenuIcon, role.MenuURL,
		role.RoleView, role.RoleCreate, role.RoleUpdate, role.RoleDelete,
		role.RoleOrder, role.Status, role.ID,
	)
	return err
}

func (r *menuRoleRepository) FindByID(ctx context.Context, id int64) (*model.MenuRole, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT id, menu_id, user_level_id, parent_menu_code, menu_icon, menu_url, 
		        role_view, role_create, role_update, role_delete, role_order, status, created_at, updated_at
		 FROM menu_role WHERE id=$1`, id)

	var role model.MenuRole
	if err := row.Scan(
		&role.ID, &role.MenuID, &role.UserLevelID, &role.ParentMenuCode, &role.MenuIcon, &role.MenuURL,
		&role.RoleView, &role.RoleCreate, &role.RoleUpdate, &role.RoleDelete,
		&role.RoleOrder, &role.Status, &role.CreatedAt, &role.UpdatedAt,
	); err != nil {
		return nil, err
	}
	return &role, nil
}

func (r *menuRoleRepository) FindAll(ctx context.Context) ([]model.MenuRole, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, menu_id, user_level_id, parent_menu_code, menu_icon, menu_url, 
		        role_view, role_create, role_update, role_delete, role_order, status, created_at, updated_at
		 FROM menu_role`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []model.MenuRole
	for rows.Next() {
		var role model.MenuRole
		if err := rows.Scan(
			&role.ID, &role.MenuID, &role.UserLevelID, &role.ParentMenuCode, &role.MenuIcon, &role.MenuURL,
			&role.RoleView, &role.RoleCreate, &role.RoleUpdate, &role.RoleDelete,
			&role.RoleOrder, &role.Status, &role.CreatedAt, &role.UpdatedAt,
		); err != nil {
			return nil, err
		}
		list = append(list, role)
	}
	return list, nil
}

func (r *menuRoleRepository) Delete(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM menu_role WHERE id=$1`, id)
	return err
}
