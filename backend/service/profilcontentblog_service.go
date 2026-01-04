package service

import (
	"context"
	"time"

	"github.com/muhammadridwansurya/api-go/dto"
	"github.com/muhammadridwansurya/api-go/model"
	"github.com/muhammadridwansurya/api-go/repository"
)

type ProfileContentBlogService interface {
	Create(ctx context.Context, req *dto.CreateProfileContentBlogRequest) (*dto.ProfileContentBlogResponse, error)
	Update(ctx context.Context, id int64, req *dto.UpdateProfileContentBlogRequest) (*dto.ProfileContentBlogResponse, error)
	FindByID(ctx context.Context, id int64) (*dto.ProfileContentBlogResponse, error)
	FindAll(ctx context.Context) ([]dto.ProfileContentBlogResponse, error)
	Delete(ctx context.Context, id int64) error
}

type profileContentBlogService struct {
	repo repository.ProfileContentBlogRepository
}

func NewProfileContentBlogService(repo repository.ProfileContentBlogRepository) ProfileContentBlogService {
	return &profileContentBlogService{repo: repo}
}

func (s *profileContentBlogService) Create(ctx context.Context, req *dto.CreateProfileContentBlogRequest) (*dto.ProfileContentBlogResponse, error) {
	profile := &model.ProfileContentBlog{
		MenuRoleID: req.MenuRoleID,
		Slug:       req.Slug,
		Name:       req.Name,
		Logo:       req.Logo,
		Content:    req.Content,
		Tipe:       req.Tipe,
		Order:      req.Order,
		Status:     req.Status,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
	if err := s.repo.Create(ctx, profile); err != nil {
		return nil, err
	}
	return toProfileContentBlogResponse(profile), nil
}

func (s *profileContentBlogService) Update(ctx context.Context, id int64, req *dto.UpdateProfileContentBlogRequest) (*dto.ProfileContentBlogResponse, error) {
	profile, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.Slug != nil {
		profile.Slug = *req.Slug
	}
	if req.Name != nil {
		profile.Name = *req.Name
	}
	if req.Logo != nil {
		profile.Logo = req.Logo
	}
	if req.Content != nil {
		profile.Content = *req.Content
	}
	if req.Tipe != nil {
		profile.Tipe = *req.Tipe
	}
	if req.Order != nil {
		profile.Order = *req.Order
	}
	if req.Status != nil {
		profile.Status = *req.Status
	}
	profile.UpdatedAt = time.Now()

	if err := s.repo.Update(ctx, profile); err != nil {
		return nil, err
	}
	return toProfileContentBlogResponse(profile), nil
}

func (s *profileContentBlogService) FindByID(ctx context.Context, id int64) (*dto.ProfileContentBlogResponse, error) {
	profile, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return toProfileContentBlogResponse(profile), nil
}

func (s *profileContentBlogService) FindAll(ctx context.Context) ([]dto.ProfileContentBlogResponse, error) {
	profiles, err := s.repo.FindAll(ctx)
	if err != nil {
		return nil, err
	}
	var resp []dto.ProfileContentBlogResponse
	for _, p := range profiles {
		resp = append(resp, *toProfileContentBlogResponse(&p))
	}
	return resp, nil
}

func (s *profileContentBlogService) Delete(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}

// mapper
func toProfileContentBlogResponse(profile *model.ProfileContentBlog) *dto.ProfileContentBlogResponse {
	return &dto.ProfileContentBlogResponse{
		ID:         profile.ID,
		MenuRoleID: profile.MenuRoleID,
		Slug:       profile.Slug,
		Name:       profile.Name,
		Logo:       profile.Logo,
		Content:    profile.Content,
		Tipe:       profile.Tipe,
		Order:      profile.Order,
		Status:     profile.Status,
		CreatedAt:  profile.CreatedAt.Format(time.RFC3339),
		UpdatedAt:  profile.UpdatedAt.Format(time.RFC3339),
	}
}
