package routes

import (
	"database/sql"

	"github.com/labstack/echo/v4"
	controller "github.com/muhammadridwansurya/api-go/controller"
	"github.com/muhammadridwansurya/api-go/middlewares"
	repository "github.com/muhammadridwansurya/api-go/repository"
	service "github.com/muhammadridwansurya/api-go/service"
)

type Repositories struct {
	AuthRepository         repository.AuthRepositoryInterface
	UserRepository         repository.UserRepositoryInterface
	ActivityLogsRepository repository.ActivityLogsRepositoryInterface
	RolesRepository        repository.RolesRepositoryInterface
	UserRoleRepository     repository.UserRoleRepositoryInterface
	MenuRoleRepository     repository.MenuRoleRepository
}

type Services struct {
	AuthService     service.AuthServiceInterface
	UsersService    service.UsersServiceInterface
	UserRoleService service.UserRoleServiceInterface
	RolesService    service.RolesServiceInterface
	MenuRoleService service.MenuRoleServiceInterface
}

func InitRepositories(db *sql.DB) *Repositories {
	return &Repositories{
		AuthRepository:         repository.InitAuthRepository(db),
		UserRepository:         repository.InitUserRepository(db),
		ActivityLogsRepository: repository.InitActivityLogsRepository(db),
		RolesRepository:        repository.InitRolesRepository(db),
		UserRoleRepository:     repository.InitUserRoleRepository(db),
		MenuRoleRepository:     repository.InitMenuRoleRepository(db),
	}
}

func InitServices(repo *Repositories) *Services {
	return &Services{
		AuthService:     service.InitAuthService(repo.AuthRepository, repo.ActivityLogsRepository),
		UsersService:    service.InitUsersService(repo.UserRepository),
		RolesService:    service.InitRolesService(repo.RolesRepository),
		UserRoleService: service.InitUserRoleService(repo.UserRoleRepository),
	}
}

func InitRoutes(e *echo.Echo, svcs *Services, mw middlewares.Middlewares) {
	controller.InitAuthController(e, svcs.AuthService, mw)
	controller.InitUsersController(e, svcs.UsersService, mw)
	controller.InitRolesController(e, svcs.RolesService, mw)
	controller.InitUserRoleController(e, svcs.UserRoleService, mw)
	controller.InitMenuRoleController(e, svcs.MenuRoleService, mw)
}
