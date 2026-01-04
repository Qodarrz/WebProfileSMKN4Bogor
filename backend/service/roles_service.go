package service

import (
	"context"

	"github.com/muhammadridwansurya/api-go/dto"
	"github.com/muhammadridwansurya/api-go/model"
	repo "github.com/muhammadridwansurya/api-go/repository"
)

type RolesServiceInterface interface {
	GetDaftarRoles(ctx context.Context) ([]model.UserLevel, error)
	GetRoleByID(ctx context.Context, id string) (*model.UserLevel, error)
	CreateRole(ctx context.Context, req *dto.RoleRequest) (*model.UserLevel, error)
	UpdateRole(ctx context.Context, id string, req *dto.RoleRequest) (*model.UserLevel, error)
	DeleteRole(ctx context.Context, id string) (*model.UserLevel, error)
}

type rolesService struct {
	repo repo.RolesRepositoryInterface
}

func InitRolesService(r repo.RolesRepositoryInterface) RolesServiceInterface {
	return &rolesService{repo: r}
}

func (s *rolesService) GetDaftarRoles(ctx context.Context) ([]model.UserLevel, error) {
	return s.repo.GetDaftarRoles(ctx)
}

func (s *rolesService) GetRoleByID(ctx context.Context, id string) (*model.UserLevel, error) {
	return s.repo.GetRoleByID(ctx, id)
}

func (s *rolesService) CreateRole(ctx context.Context, req *dto.RoleRequest) (*model.UserLevel, error) {
	return s.repo.CreateRole(ctx, req)
}

func (s *rolesService) UpdateRole(ctx context.Context, id string, req *dto.RoleRequest) (*model.UserLevel, error) {
	return s.repo.UpdateRole(ctx, id, req)
}

func (s *rolesService) DeleteRole(ctx context.Context, id string) (*model.UserLevel, error) {
	return s.repo.DeleteRole(ctx, id)
}
