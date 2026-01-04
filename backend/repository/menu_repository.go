package repository

import (
	"context"
	"database/sql"

	"github.com/muhammadridwansurya/api-go/model"
)

type MenuRepository interface {
	Create(ctx context.Context, menu *model.Menu) error
	Update(ctx context.Context, menu *model.Menu) error
	FindByID(ctx context.Context, id int64) (*model.Menu, error)
	FindAll(ctx context.Context) ([]model.Menu, error)
	Delete(ctx context.Context, id int64) error
}

type menuRepository struct {
	db *sql.DB
}

func NewMenuRepository(db *sql.DB) MenuRepository {
	return &menuRepository{db: db}
}

func (r *menuRepository) Create(ctx context.Context, menu *model.Menu) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO menu (menu_code, menu_name, menu_type, status, created_at, updated_at)
		 VALUES ($1,$2,$3,$4,now(),now())`,
		menu.MenuCode, menu.MenuName, menu.MenuType, menu.Status,
	)
	return err
}

func (r *menuRepository) Update(ctx context.Context, menu *model.Menu) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE menu SET menu_name=$1, menu_type=$2, status=$3, updated_at=now() WHERE id=$4`,
		menu.MenuName, menu.MenuType, menu.Status, menu.ID,
	)
	return err
}

func (r *menuRepository) FindByID(ctx context.Context, id int64) (*model.Menu, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT id, menu_code, menu_name, menu_type, status, created_at, updated_at FROM menu WHERE id=$1`, id)

	var m model.Menu
	if err := row.Scan(&m.ID, &m.MenuCode, &m.MenuName, &m.MenuType, &m.Status, &m.CreatedAt, &m.UpdatedAt); err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *menuRepository) FindAll(ctx context.Context) ([]model.Menu, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, menu_code, menu_name, menu_type, status, created_at, updated_at FROM menu`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []model.Menu
	for rows.Next() {
		var m model.Menu
		if err := rows.Scan(&m.ID, &m.MenuCode, &m.MenuName, &m.MenuType, &m.Status, &m.CreatedAt, &m.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, m)
	}
	return list, nil
}

func (r *menuRepository) Delete(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM menu WHERE id=$1`, id)
	return err
}
