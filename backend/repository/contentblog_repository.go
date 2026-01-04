package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/muhammadridwansurya/api-go/model"
)

type ContentBlogRepository interface {
	Create(ctx context.Context, blog *model.ContentBlog) error
	Update(ctx context.Context, blog *model.ContentBlog) error
	FindByID(ctx context.Context, id int64) (*model.ContentBlog, error)
	FindAll(ctx context.Context) ([]model.ContentBlog, error)
	Delete(ctx context.Context, id int64) error
}

type contentBlogRepository struct {
	db *sql.DB
}

func NewContentBlogRepository(db *sql.DB) ContentBlogRepository {
	return &contentBlogRepository{db: db}
}

func (r *contentBlogRepository) Create(ctx context.Context, blog *model.ContentBlog) error {
	query := `
		INSERT INTO content_blog 
		(user_role_id, last_update_by_user_role_id, menu_role_id, slug, title, description, content, tipe, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		RETURNING id, created_at, updated_at;
	`
	return r.db.QueryRowContext(ctx, query,
		blog.UserRoleID,
		blog.LastUpdateByUserRoleID,
		blog.MenuRoleID,
		blog.Slug,
		blog.Title,
		blog.Description,
		blog.Content,
		blog.Tipe,
		blog.Status,
		time.Now(),
		time.Now(),
	).Scan(&blog.ID, &blog.CreatedAt, &blog.UpdatedAt)
}

func (r *contentBlogRepository) Update(ctx context.Context, blog *model.ContentBlog) error {
	query := `
		UPDATE content_blog 
		SET title = ?, description = ?, content = ?, tipe = ?, status = ?, updated_at = ?
		WHERE id = ?
	`
	_, err := r.db.ExecContext(ctx, query,
		blog.Title, blog.Description, blog.Content, blog.Tipe, blog.Status, time.Now(), blog.ID,
	)
	return err
}

func (r *contentBlogRepository) FindByID(ctx context.Context, id int64) (*model.ContentBlog, error) {
	query := `SELECT * FROM content_blog WHERE id = ?`
	row := r.db.QueryRowContext(ctx, query, id)

	var blog model.ContentBlog
	err := row.Scan(
		&blog.ID,
		&blog.UserRoleID,
		&blog.LastUpdateByUserRoleID,
		&blog.MenuRoleID,
		&blog.Slug,
		&blog.Title,
		&blog.Description,
		&blog.Content,
		&blog.Tipe,
		&blog.Status,
		&blog.CreatedAt,
		&blog.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &blog, nil
}

func (r *contentBlogRepository) FindAll(ctx context.Context) ([]model.ContentBlog, error) {
	query := `SELECT * FROM content_blog ORDER BY created_at DESC`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var blogs []model.ContentBlog
	for rows.Next() {
		var blog model.ContentBlog
		err := rows.Scan(
			&blog.ID,
			&blog.UserRoleID,
			&blog.LastUpdateByUserRoleID,
			&blog.MenuRoleID,
			&blog.Slug,
			&blog.Title,
			&blog.Description,
			&blog.Content,
			&blog.Tipe,
			&blog.Status,
			&blog.CreatedAt,
			&blog.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		blogs = append(blogs, blog)
	}
	return blogs, nil
}

func (r *contentBlogRepository) Delete(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM content_blog WHERE id = ?`, id)
	return err
}
