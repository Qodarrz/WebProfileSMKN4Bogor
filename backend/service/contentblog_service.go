package service

import (
	"context"
	"time"

	"github.com/muhammadridwansurya/api-go/dto"
	"github.com/muhammadridwansurya/api-go/model"
	"github.com/muhammadridwansurya/api-go/repository"
)

type ContentBlogService interface {
	Create(ctx context.Context, req *dto.CreateContentBlogRequest) (*dto.ContentBlogResponse, error)
	Update(ctx context.Context, id int64, req *dto.UpdateContentBlogRequest) (*dto.ContentBlogResponse, error)
	FindByID(ctx context.Context, id int64) (*dto.ContentBlogResponse, error)
	FindAll(ctx context.Context) ([]dto.ContentBlogResponse, error)
	Delete(ctx context.Context, id int64) error
}

type contentBlogService struct {
	repo repository.ContentBlogRepository
}

func NewContentBlogService(repo repository.ContentBlogRepository) ContentBlogService {
	return &contentBlogService{repo: repo}
}

func (s *contentBlogService) Create(ctx context.Context, req *dto.CreateContentBlogRequest) (*dto.ContentBlogResponse, error) {
	blog := &model.ContentBlog{
		UserRoleID:             req.UserRoleID,
		LastUpdateByUserRoleID: req.LastUpdateByUserRoleID,
		MenuRoleID:             req.MenuRoleID,
		Slug:                   req.Slug,
		Title:                  req.Title,
		Description:            req.Description,
		Content:                req.Content,
		Tipe:                   req.Tipe,
		Status:                 req.Status,
		CreatedAt:              time.Now(),
		UpdatedAt:              time.Now(),
	}
	if err := s.repo.Create(ctx, blog); err != nil {
		return nil, err
	}
	return toContentBlogResponse(blog), nil
}

func (s *contentBlogService) Update(ctx context.Context, id int64, req *dto.UpdateContentBlogRequest) (*dto.ContentBlogResponse, error) {
	blog, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.Title != nil {
		blog.Title = *req.Title
	}
	if req.Description != nil {
		blog.Description = req.Description
	}
	if req.Content != nil {
		blog.Content = *req.Content
	}
	if req.Tipe != nil {
		blog.Tipe = *req.Tipe
	}
	if req.Status != nil {
		blog.Status = *req.Status
	}
	blog.UpdatedAt = time.Now()

	if err := s.repo.Update(ctx, blog); err != nil {
		return nil, err
	}
	return toContentBlogResponse(blog), nil
}

func (s *contentBlogService) FindByID(ctx context.Context, id int64) (*dto.ContentBlogResponse, error) {
	blog, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return toContentBlogResponse(blog), nil
}

func (s *contentBlogService) FindAll(ctx context.Context) ([]dto.ContentBlogResponse, error) {
	blogs, err := s.repo.FindAll(ctx)
	if err != nil {
		return nil, err
	}
	var resp []dto.ContentBlogResponse
	for _, b := range blogs {
		resp = append(resp, *toContentBlogResponse(&b))
	}
	return resp, nil
}

func (s *contentBlogService) Delete(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}

// mapper
func toContentBlogResponse(blog *model.ContentBlog) *dto.ContentBlogResponse {
	return &dto.ContentBlogResponse{
		ID:                     blog.ID,
		UserRoleID:             blog.UserRoleID,
		LastUpdateByUserRoleID: blog.LastUpdateByUserRoleID,
		MenuRoleID:             blog.MenuRoleID,
		Slug:                   blog.Slug,
		Title:                  blog.Title,
		Description:            blog.Description,
		Content:                blog.Content,
		Tipe:                   blog.Tipe,
		Status:                 blog.Status,
		CreatedAt:              blog.CreatedAt.Format(time.RFC3339),
		UpdatedAt:              blog.UpdatedAt.Format(time.RFC3339),
	}
}
