package service

import (
	"context"

	"github.com/muhammadridwansurya/api-go/dto"
	"github.com/muhammadridwansurya/api-go/model"
	"github.com/muhammadridwansurya/api-go/repository"
)

type UserRoleServiceInterface interface {
	GetDaftarUserRoles(ctx context.Context) ([]model.UserRole, error)
	GetUserRoleByID(ctx context.Context, id string) (*model.UserRole, error)
	CreateUserRole(ctx context.Context, req *dto.UserRoleRequest) (*model.UserRole, error)
	UpdateUserRole(ctx context.Context, id string, req *dto.UserRoleRequest) (*model.UserRole, error)
	DeleteUserRole(ctx context.Context, id string) (*model.UserRole, error)
}

type userRoleService struct {
	userRoleRepo repository.UserRoleRepositoryInterface
}

func InitUserRoleService(repo repository.UserRoleRepositoryInterface) UserRoleServiceInterface {
	return &userRoleService{userRoleRepo: repo}
}

func (s *userRoleService) GetDaftarUserRoles(ctx context.Context) ([]model.UserRole, error) {
	return s.userRoleRepo.GetDaftarUserRoles(ctx)
}

func (s *userRoleService) GetUserRoleByID(ctx context.Context, id string) (*model.UserRole, error) {
	return s.userRoleRepo.GetUserRoleByID(ctx, id)
}

func (s *userRoleService) CreateUserRole(ctx context.Context, req *dto.UserRoleRequest) (*model.UserRole, error) {
	return s.userRoleRepo.CreateUserRole(ctx, req)
}

func (s *userRoleService) UpdateUserRole(ctx context.Context, id string, req *dto.UserRoleRequest) (*model.UserRole, error) {
	return s.userRoleRepo.UpdateUserRole(ctx, id, req)
}

func (s *userRoleService) DeleteUserRole(ctx context.Context, id string) (*model.UserRole, error) {
	return s.userRoleRepo.DeleteUserRole(ctx, id)
}
