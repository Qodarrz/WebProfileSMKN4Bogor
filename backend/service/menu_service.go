package service

import (
	"context"

	"github.com/muhammadridwansurya/api-go/dto"
	"github.com/muhammadridwansurya/api-go/model"
	"github.com/muhammadridwansurya/api-go/repository"
)

type MenuServiceInterface interface {
	Create(ctx context.Context, req *dto.CreateMenuRequest) (*dto.MenuResponse, error)
	Update(ctx context.Context, id int64, req *dto.UpdateMenuRequest) (*dto.MenuResponse, error)
	FindByID(ctx context.Context, id int64) (*dto.MenuResponse, error)
	FindAll(ctx context.Context) ([]dto.MenuResponse, error)
	Delete(ctx context.Context, id int64) error
}

type menuService struct {
	repo repository.MenuRepository
}

func NewMenuService(repo repository.MenuRepository) MenuServiceInterface {
	return &menuService{repo: repo}
}

func (s *menuService) Create(ctx context.Context, req *dto.CreateMenuRequest) (*dto.MenuResponse, error) {
	m := &model.Menu{
		MenuCode: req.MenuCode,
		MenuName: req.MenuName,
		MenuType: model.MenuType(req.MenuType),
		Status:   req.Status,
	}
	if err := s.repo.Create(ctx, m); err != nil {
		return nil, err
	}
	return &dto.MenuResponse{
		ID:       m.ID,
		MenuCode: m.MenuCode,
		MenuName: m.MenuName,
		MenuType: string(m.MenuType),
		Status:   m.Status,
	}, nil
}

func (s *menuService) Update(ctx context.Context, id int64, req *dto.UpdateMenuRequest) (*dto.MenuResponse, error) {
	m, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	m.MenuName = req.MenuName
	m.MenuType = model.MenuType(req.MenuType)
	m.Status = req.Status

	if err := s.repo.Update(ctx, m); err != nil {
		return nil, err
	}
	return &dto.MenuResponse{
		ID:       m.ID,
		MenuCode: m.MenuCode,
		MenuName: m.MenuName,
		MenuType: string(m.MenuType),
		Status:   m.Status,
	}, nil
}

func (s *menuService) FindByID(ctx context.Context, id int64) (*dto.MenuResponse, error) {
	m, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return &dto.MenuResponse{
		ID:       m.ID,
		MenuCode: m.MenuCode,
		MenuName: m.MenuName,
		MenuType: string(m.MenuType),
		Status:   m.Status,
	}, nil
}

func (s *menuService) FindAll(ctx context.Context) ([]dto.MenuResponse, error) {
	list, err := s.repo.FindAll(ctx)
	if err != nil {
		return nil, err
	}
	var res []dto.MenuResponse
	for _, m := range list {
		res = append(res, dto.MenuResponse{
			ID:       m.ID,
			MenuCode: m.MenuCode,
			MenuName: m.MenuName,
			MenuType: string(m.MenuType),
			Status:   m.Status,
		})
	}
	return res, nil
}

func (s *menuService) Delete(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}
