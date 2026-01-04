package service

import (
	"context"

	"github.com/muhammadridwansurya/api-go/dto"
	"github.com/muhammadridwansurya/api-go/model"
	"github.com/muhammadridwansurya/api-go/repository"
)

type MenuRoleServiceInterface interface {
	Create(ctx context.Context, req *dto.CreateMenuRoleRequest) (*dto.MenuRoleResponse, error)
	Update(ctx context.Context, id int64, req *dto.UpdateMenuRoleRequest) (*dto.MenuRoleResponse, error)
	FindByID(ctx context.Context, id int64) (*dto.MenuRoleResponse, error)
	FindAll(ctx context.Context) ([]dto.MenuRoleResponse, error)
	Delete(ctx context.Context, id int64) error
}

type menuRoleService struct {
	repo repository.MenuRoleRepository
}

func NewMenuRoleService(repo repository.MenuRoleRepository) MenuRoleServiceInterface {
	return &menuRoleService{repo: repo}
}

func (s *menuRoleService) Create(ctx context.Context, req *dto.CreateMenuRoleRequest) (*dto.MenuRoleResponse, error) {
	role := &model.MenuRole{
		MenuID:         req.MenuID,
		UserLevelID:    req.UserLevelID,
		ParentMenuCode: req.ParentMenuCode,
		MenuIcon:       req.MenuIcon,
		MenuURL:        req.MenuURL,
		RoleView:       req.RoleView,
		RoleCreate:     req.RoleCreate,
		RoleUpdate:     req.RoleUpdate,
		RoleDelete:     req.RoleDelete,
		RoleOrder:      req.RoleOrder,
		Status:         req.Status,
	}
	if err := s.repo.Create(ctx, role); err != nil {
		return nil, err
	}
	return &dto.MenuRoleResponse{
		ID:             role.ID,
		MenuID:         role.MenuID,
		UserLevelID:    role.UserLevelID,
		ParentMenuCode: role.ParentMenuCode,
		MenuIcon:       role.MenuIcon,
		MenuURL:        role.MenuURL,
		RoleView:       role.RoleView,
		RoleCreate:     role.RoleCreate,
		RoleUpdate:     role.RoleUpdate,
		RoleDelete:     role.RoleDelete,
		RoleOrder:      role.RoleOrder,
		Status:         role.Status,
	}, nil
}

func (s *menuRoleService) Update(ctx context.Context, id int64, req *dto.UpdateMenuRoleRequest) (*dto.MenuRoleResponse, error) {
	role, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	role.ParentMenuCode = req.ParentMenuCode
	role.MenuIcon = req.MenuIcon
	role.MenuURL = req.MenuURL
	role.RoleView = req.RoleView
	role.RoleCreate = req.RoleCreate
	role.RoleUpdate = req.RoleUpdate
	role.RoleDelete = req.RoleDelete
	role.RoleOrder = req.RoleOrder
	role.Status = req.Status

	if err := s.repo.Update(ctx, role); err != nil {
		return nil, err
	}
	return &dto.MenuRoleResponse{
		ID:             role.ID,
		MenuID:         role.MenuID,
		UserLevelID:    role.UserLevelID,
		ParentMenuCode: role.ParentMenuCode,
		MenuIcon:       role.MenuIcon,
		MenuURL:        role.MenuURL,
		RoleView:       role.RoleView,
		RoleCreate:     role.RoleCreate,
		RoleUpdate:     role.RoleUpdate,
		RoleDelete:     role.RoleDelete,
		RoleOrder:      role.RoleOrder,
		Status:         role.Status,
	}, nil
}

func (s *menuRoleService) FindByID(ctx context.Context, id int64) (*dto.MenuRoleResponse, error) {
	role, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return &dto.MenuRoleResponse{
		ID:             role.ID,
		MenuID:         role.MenuID,
		UserLevelID:    role.UserLevelID,
		ParentMenuCode: role.ParentMenuCode,
		MenuIcon:       role.MenuIcon,
		MenuURL:        role.MenuURL,
		RoleView:       role.RoleView,
		RoleCreate:     role.RoleCreate,
		RoleUpdate:     role.RoleUpdate,
		RoleDelete:     role.RoleDelete,
		RoleOrder:      role.RoleOrder,
		Status:         role.Status,
	}, nil
}

func (s *menuRoleService) FindAll(ctx context.Context) ([]dto.MenuRoleResponse, error) {
	list, err := s.repo.FindAll(ctx)
	if err != nil {
		return nil, err
	}
	var res []dto.MenuRoleResponse
	for _, role := range list {
		res = append(res, dto.MenuRoleResponse{
			ID:             role.ID,
			MenuID:         role.MenuID,
			UserLevelID:    role.UserLevelID,
			ParentMenuCode: role.ParentMenuCode,
			MenuIcon:       role.MenuIcon,
			MenuURL:        role.MenuURL,
			RoleView:       role.RoleView,
			RoleCreate:     role.RoleCreate,
			RoleUpdate:     role.RoleUpdate,
			RoleDelete:     role.RoleDelete,
			RoleOrder:      role.RoleOrder,
			Status:         role.Status,
		})
	}
	return res, nil
}

func (s *menuRoleService) Delete(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}
