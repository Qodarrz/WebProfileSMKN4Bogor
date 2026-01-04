package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/muhammadridwansurya/api-go/model"
)

type ProfileContentBlogRepository interface {
	Create(ctx context.Context, profile *model.ProfileContentBlog) error
	Update(ctx context.Context, profile *model.ProfileContentBlog) error
	FindByID(ctx context.Context, id int64) (*model.ProfileContentBlog, error)
	FindAll(ctx context.Context) ([]model.ProfileContentBlog, error)
	Delete(ctx context.Context, id int64) error
}

type profileContentBlogRepository struct {
	db *sql.DB
}

func NewProfileContentBlogRepository(db *sql.DB) ProfileContentBlogRepository {
	return &profileContentBlogRepository{db: db}
}

func (r *profileContentBlogRepository) Create(ctx context.Context, profile *model.ProfileContentBlog) error {
	query := `
		INSERT INTO profile_content_blog 
		(menu_role_id, slug, name, logo, content, tipe, "order", status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		RETURNING id, created_at, updated_at;
	`
	return r.db.QueryRowContext(ctx, query,
		profile.MenuRoleID,
		profile.Slug,
		profile.Name,
		profile.Logo,
		profile.Content,
		profile.Tipe,
		profile.Order,
		profile.Status,
		time.Now(),
		time.Now(),
	).Scan(&profile.ID, &profile.CreatedAt, &profile.UpdatedAt)
}

func (r *profileContentBlogRepository) Update(ctx context.Context, profile *model.ProfileContentBlog) error {
	query := `
		UPDATE profile_content_blog 
		SET slug = ?, name = ?, logo = ?, content = ?, tipe = ?, "order" = ?, status = ?, updated_at = ?
		WHERE id = ?
	`
	_, err := r.db.ExecContext(ctx, query,
		profile.Slug, profile.Name, profile.Logo, profile.Content, profile.Tipe, profile.Order, profile.Status, time.Now(), profile.ID,
	)
	return err
}

func (r *profileContentBlogRepository) FindByID(ctx context.Context, id int64) (*model.ProfileContentBlog, error) {
	query := `SELECT id, menu_role_id, slug, name, logo, content, tipe, "order", status, created_at, updated_at 
	          FROM profile_content_blog WHERE id = ?`
	row := r.db.QueryRowContext(ctx, query, id)

	var profile model.ProfileContentBlog
	err := row.Scan(
		&profile.ID,
		&profile.MenuRoleID,
		&profile.Slug,
		&profile.Name,
		&profile.Logo,
		&profile.Content,
		&profile.Tipe,
		&profile.Order,
		&profile.Status,
		&profile.CreatedAt,
		&profile.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &profile, nil
}

func (r *profileContentBlogRepository) FindAll(ctx context.Context) ([]model.ProfileContentBlog, error) {
	query := `SELECT id, menu_role_id, slug, name, logo, content, tipe, "order", status, created_at, updated_at 
	          FROM profile_content_blog ORDER BY created_at DESC`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var profiles []model.ProfileContentBlog
	for rows.Next() {
		var profile model.ProfileContentBlog
		err := rows.Scan(
			&profile.ID,
			&profile.MenuRoleID,
			&profile.Slug,
			&profile.Name,
			&profile.Logo,
			&profile.Content,
			&profile.Tipe,
			&profile.Order,
			&profile.Status,
			&profile.CreatedAt,
			&profile.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		profiles = append(profiles, profile)
	}
	return profiles, nil
}

func (r *profileContentBlogRepository) Delete(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM profile_content_blog WHERE id = ?`, id)
	return err
}
